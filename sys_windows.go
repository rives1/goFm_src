//go:build windows

package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
)

var (
	shell32              = windows.NewLazySystemDLL("shell32.dll")
	procSHFileOperationW = shell32.NewProc("SHFileOperationW")
	kernel32             = windows.NewLazySystemDLL("kernel32.dll")
	procGetOEMCP         = kernel32.NewProc("GetOEMCP")
)

// listDrives returns the mounted drives, e.g. ["C:\", "D:\"].
func listDrives() []string {
	mask, err := windows.GetLogicalDrives()
	if err != nil {
		return nil
	}
	var out []string
	for i := 0; i < 26; i++ {
		if mask&(1<<uint(i)) != 0 {
			out = append(out, string(rune('A'+i))+`:\`)
		}
	}
	return out
}

// fileAttrs returns the Windows attributes (R H S A) and whether the file is hidden.
func fileAttrs(fi fs.FileInfo) (string, bool) {
	d, ok := fi.Sys().(*syscall.Win32FileAttributeData)
	if !ok {
		return "", false
	}
	a := d.FileAttributes
	flag := func(bit uint32, c byte) byte {
		if a&bit != 0 {
			return c
		}
		return '-'
	}
	s := string([]byte{
		flag(windows.FILE_ATTRIBUTE_READONLY, 'R'),
		flag(windows.FILE_ATTRIBUTE_HIDDEN, 'H'),
		flag(windows.FILE_ATTRIBUTE_SYSTEM, 'S'),
		flag(windows.FILE_ATTRIBUTE_ARCHIVE, 'A'),
	})
	return s, a&(windows.FILE_ATTRIBUTE_HIDDEN|windows.FILE_ATTRIBUTE_SYSTEM) != 0
}

func createdTime(fi fs.FileInfo) (time.Time, bool) {
	d, ok := fi.Sys().(*syscall.Win32FileAttributeData)
	if !ok {
		return time.Time{}, false
	}
	return time.Unix(0, d.CreationTime.Nanoseconds()), true
}

// openWithDefault opens the file with its associated program (like a double-click in Explorer).
func openWithDefault(path string) error {
	verb, _ := windows.UTF16PtrFromString("open")
	file, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	dir, _ := windows.UTF16PtrFromString(filepath.Dir(path))
	return windows.ShellExecute(0, verb, file, nil, dir, windows.SW_SHOWNORMAL)
}

// SHFILEOPSTRUCTW, 64-bit layout (amd64/arm64). On 386 the struct is packed and this layout is wrong.
type shFileOpStruct struct {
	hwnd                  uintptr
	wFunc                 uint32
	pFrom                 *uint16
	pTo                   *uint16
	fFlags                uint16
	fAnyOperationsAborted int32
	hNameMappings         uintptr
	lpszProgressTitle     *uint16
}

const (
	foDelete           = 0x0003
	fofSilent          = 0x0004
	fofNoConfirmation  = 0x0010
	fofAllowUndo       = 0x0040 // = Recycle Bin
	fofNoErrorUI       = 0x0400
	fofWantNukeWarning = 0x4000 // warn if a file would be destroyed instead of recycled
)

// moveToTrash moves the paths to the Windows Recycle Bin.
func moveToTrash(paths []string) error {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		return errors.New("Recycle Bin supported on 64-bit Windows only")
	}
	var buf []uint16
	for _, p := range paths {
		abs, err := filepath.Abs(p)
		if err != nil {
			return err
		}
		buf = append(buf, utf16.Encode([]rune(abs))...)
		buf = append(buf, 0)
	}
	buf = append(buf, 0) // pFrom needs a double terminator
	op := shFileOpStruct{
		wFunc:  foDelete,
		pFrom:  &buf[0],
		fFlags: fofAllowUndo | fofNoConfirmation | fofSilent | fofNoErrorUI | fofWantNukeWarning,
	}
	ret, _, _ := procSHFileOperationW.Call(uintptr(unsafe.Pointer(&op)))
	if ret != 0 {
		return fmt.Errorf("SHFileOperation returned code 0x%X", ret)
	}
	if op.fAnyOperationsAborted != 0 {
		return errors.New("operation aborted (some items may not have been recycled)")
	}
	return nil
}

// oemDecoder returns a decoder for the system OEM code page (CP850 for Italian).
func oemDecoder() *encoding.Decoder {
	cp, _, _ := procGetOEMCP.Call()
	switch cp {
	case 850:
		return charmap.CodePage850.NewDecoder()
	case 852:
		return charmap.CodePage852.NewDecoder()
	case 858:
		return charmap.CodePage858.NewDecoder()
	case 866:
		return charmap.CodePage866.NewDecoder()
	default:
		return charmap.CodePage437.NewDecoder()
	}
}

var (
	netapi32         = windows.NewLazySystemDLL("netapi32.dll")
	procNetShareEnum = netapi32.NewProc("NetShareEnum")
)

// SHARE_INFO_1 (64-bit layout).
type shareInfo1 struct {
	netname *uint16
	typ     uint32
	remark  *uint16
}

const (
	stypeMask    = 0x000000FF
	stypeDisk    = 0x00000000
	stypeSpecial = 0x80000000 // C$, ADMIN$, IPC$ ...
)

// listShares returns the disk shares published by \\server.
func listShares(server string) ([]shareEntry, error) {
	srv, err := windows.UTF16PtrFromString(server)
	if err != nil {
		return nil, err
	}
	var buf *byte
	var read, total, resume uint32
	ret, _, _ := procNetShareEnum.Call(
		uintptr(unsafe.Pointer(srv)), 1, uintptr(unsafe.Pointer(&buf)),
		0xFFFFFFFF, // MAX_PREFERRED_LENGTH: everything in one call
		uintptr(unsafe.Pointer(&read)), uintptr(unsafe.Pointer(&total)), uintptr(unsafe.Pointer(&resume)))
	if buf != nil {
		defer windows.NetApiBufferFree(buf)
	}
	if ret != 0 && ret != uintptr(windows.ERROR_MORE_DATA) {
		return nil, fmt.Errorf("cannot list shares of %s: %w", server, syscall.Errno(ret))
	}
	if buf == nil || read == 0 {
		return nil, nil
	}
	var out []shareEntry
	for _, it := range unsafe.Slice((*shareInfo1)(unsafe.Pointer(buf)), read) {
		if it.typ&stypeMask != stypeDisk {
			continue // printers, IPC, devices
		}
		out = append(out, shareEntry{
			name:    windows.UTF16PtrToString(it.netname),
			remark:  windows.UTF16PtrToString(it.remark),
			special: it.typ&stypeSpecial != 0,
		})
	}
	return out, nil
}

// ---------- file copy with CopyFileEx ----------
//
// CopyFileEx is the copy engine used by Explorer and robocopy. Compared with a
// read/write loop it lets Windows pick the best I/O for the medium and, where the
// server and protocol support it, offload the copy: between two folders of the same
// SMB server (server-side copy) or of the same storage array (ODX) the data does
// not travel through this PC. It also copies attributes and dates in one go.

var (
	procCopyFileExW = kernel32.NewProc("CopyFileExW")
	copyCallback    = syscall.NewCallback(copyProgress) // created once: callbacks are a limited resource
	copyStates      sync.Map                            // id -> *copyState, one per running copy
	copySeq         atomic.Uintptr
)

const (
	copyFileNoBuffering = 0x00001000 // COPY_FILE_NO_BUFFERING
	progressContinue    = 0          // PROGRESS_CONTINUE
	progressCancel      = 1          // PROGRESS_CANCEL: Windows stops and deletes the partial file
	errRequestAborted   = syscall.Errno(1235)
	unbufferedMin       = 256 << 20 // from this size on, bypass the system cache (as robocopy /J)
)

type copyState struct {
	o    *opCtx
	last int64
}

// copyProgress is the LPPROGRESS_ROUTINE. All arguments are register-sized on 64-bit
// Windows (LARGE_INTEGER is passed by value as one 64-bit value).
func copyProgress(totalSize, transferred, streamSize, streamTransferred, streamNumber, reason, hSrc, hDst, data uintptr) uintptr {
	v, ok := copyStates.Load(data)
	if !ok {
		return progressContinue
	}
	st := v.(*copyState)
	t := int64(transferred)
	st.o.bytes.Add(t - st.last)
	st.last = t
	// v1.18: a pause holds the copy here, between two chunks (CopyFileEx calls back
	// from the copying thread and waits for the answer). A server-side copy may call
	// back only at the end of the file: the pause then starts with the next file.
	st.o.waitIfPaused()
	if st.o.cancelled() {
		return progressCancel
	}
	return progressContinue
}

// longPath adds the \\?\ prefix so CopyFileEx accepts paths longer than 260 characters.
func longPath(p string) string {
	abs, err := filepath.Abs(p)
	if err != nil || strings.HasPrefix(abs, `\\?\`) {
		return p
	}
	if strings.HasPrefix(abs, `\\`) {
		return `\\?\UNC\` + abs[2:]
	}
	return `\\?\` + abs
}

func copyFileNative(o *opCtx, src, dst string, fi fs.FileInfo) error {
	s16, err := windows.UTF16PtrFromString(longPath(src))
	if err != nil {
		return err
	}
	d16, err := windows.UTF16PtrFromString(longPath(dst))
	if err != nil {
		return err
	}
	id := copySeq.Add(1)
	st := &copyState{o: o}
	copyStates.Store(id, st)
	defer copyStates.Delete(id)
	var flags uintptr
	if fi.Size() >= unbufferedMin {
		flags |= copyFileNoBuffering
	}
	r, _, e := procCopyFileExW.Call(uintptr(unsafe.Pointer(s16)), uintptr(unsafe.Pointer(d16)),
		copyCallback, id, 0, flags)
	if r == 0 {
		if errors.Is(e, errRequestAborted) || o.cancelled() {
			return errCancelled
		}
		return e
	}
	if st.last < fi.Size() {
		o.bytes.Add(fi.Size() - st.last) // in case the last callback was skipped
	}
	return nil
}

// diskSpace returns the bytes available to this user and the total size of the
// volume holding path (local drive or network share).
func diskSpace(path string) (free, total uint64, err error) {
	if !strings.HasSuffix(path, `\`) {
		path += `\` // required for UNC paths, harmless for local ones
	}
	p16, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, 0, err
	}
	var totalFree uint64
	err = windows.GetDiskFreeSpaceEx(p16, &free, &total, &totalFree)
	return free, total, err
}

// ---------- kinds of drive (v1.12) ----------

const ioctlStorageQueryProperty = 0x002D1400 // CTL_CODE(IOCTL_STORAGE_BASE, 0x500, METHOD_BUFFERED, FILE_ANY_ACCESS)

// Bus types (STORAGE_BUS_TYPE) of external drives that Windows reports as fixed.
const (
	busType1394 = 0x4
	busTypeUsb  = 0x7
	busTypeSd   = 0xC
	busTypeMmc  = 0xD
)

// driveKind classifies a drive root such as `C:\`. GetDriveType tells network,
// removable and optical drives apart; USB disks are reported as fixed, so for fixed
// drives the bus type is asked to the storage driver (no administrator rights needed:
// the volume is opened with no access rights, only for the query).
func driveKind(root string) driveType {
	p, err := windows.UTF16PtrFromString(root)
	if err != nil {
		return driveLocal
	}
	switch windows.GetDriveType(p) {
	case windows.DRIVE_REMOTE:
		return driveNetwork
	case windows.DRIVE_REMOVABLE:
		return driveRemovable
	case windows.DRIVE_CDROM:
		return driveOptical
	case windows.DRIVE_FIXED:
		switch busType(root) {
		case busTypeUsb, busType1394, busTypeSd, busTypeMmc:
			return driveRemovable
		}
	}
	return driveLocal
}

// busType returns the STORAGE_BUS_TYPE of the disk behind a drive root, or 0.
func busType(root string) uint32 {
	if len(root) < 2 {
		return 0
	}
	vol, err := windows.UTF16PtrFromString(`\\.\` + root[:2])
	if err != nil {
		return 0
	}
	h, err := windows.CreateFile(vol, 0, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil,
		windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		return 0
	}
	defer windows.CloseHandle(h)
	// STORAGE_PROPERTY_QUERY{PropertyId: StorageDeviceProperty, QueryType: PropertyStandardQuery}
	var query [12]byte
	var out [1024]byte // STORAGE_DEVICE_DESCRIPTOR followed by its strings
	var n uint32
	if err := windows.DeviceIoControl(h, ioctlStorageQueryProperty, &query[0], uint32(len(query)),
		&out[0], uint32(len(out)), &n, nil); err != nil || n < 32 {
		return 0
	}
	return *(*uint32)(unsafe.Pointer(&out[28])) // STORAGE_DEVICE_DESCRIPTOR.BusType
}

// ---------- external editor (v1.12) ----------

const defaultEditor = "notepad.exe"

// detach starts a program without gofm's console (DETACHED_PROCESS), so a console
// program (e.g. code.cmd) cannot write over gofm's screen.
func detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x00000008}
}

// sameVolume reports whether a and b are on the same drive or share, where a rename
// is instant (v1.17). A wrong guess only costs time: a failed rename falls back to
// copying.
func sameVolume(a, b string) bool {
	return strings.EqualFold(filepath.VolumeName(a), filepath.VolumeName(b))
}

// longName turns the 8.3 short names in an existing path into the long ones
// (C:\PROGRA~1 → C:\Program Files), so the tree can find each part among the folders it
// lists (v1.21). The path is returned unchanged when it has no "~" or cannot be read.
func longName(p string) string {
	if !strings.Contains(p, "~") {
		return p
	}
	in, err := windows.UTF16PtrFromString(p)
	if err != nil {
		return p
	}
	buf := make([]uint16, 260)
	for {
		n, err := windows.GetLongPathName(in, &buf[0], uint32(len(buf)))
		if err != nil || n == 0 {
			return p
		}
		if int(n) < len(buf) { // fits (n excludes the final NUL; when too small, n includes it)
			return windows.UTF16ToString(buf[:n])
		}
		buf = make([]uint16, n)
	}
}

// ---------- clipboard (v1.29) ----------

var (
	user32                         = windows.NewLazySystemDLL("user32.dll")
	procOpenClipboard              = user32.NewProc("OpenClipboard")
	procCloseClipboard             = user32.NewProc("CloseClipboard")
	procEmptyClipboard             = user32.NewProc("EmptyClipboard")
	procSetClipboardData           = user32.NewProc("SetClipboardData")
	procGetClipboardData           = user32.NewProc("GetClipboardData")
	procIsClipboardFormatAvailable = user32.NewProc("IsClipboardFormatAvailable")
	procGetClipboardSequenceNumber = user32.NewProc("GetClipboardSequenceNumber")
	procRegisterClipboardFormatW   = user32.NewProc("RegisterClipboardFormatW")
	procGlobalAlloc                = kernel32.NewProc("GlobalAlloc")
	procGlobalFree                 = kernel32.NewProc("GlobalFree")
	procGlobalLock                 = kernel32.NewProc("GlobalLock")
	procGlobalUnlock               = kernel32.NewProc("GlobalUnlock")
	procGlobalSize                 = kernel32.NewProc("GlobalSize")
	procRtlMoveMemory              = kernel32.NewProc("RtlMoveMemory")
)

const (
	cfHDrop        = 15
	cfUnicodeText  = 13
	gmemMoveable   = 0x0002
	dropEffectCopy = 1
	dropEffectMove = 2
	dropEffectLink = 4
	maxClipBytes   = 64 << 20 // a file list larger than this is not read
)

// winClipboard is Windows' clipboard, used as Explorer does for files.
type winClipboard struct {
	dropEffect uintptr // the registered "Preferred DropEffect" format
}

func newSysClipboard() osClipboard {
	if procOpenClipboard.Find() != nil {
		return nil
	}
	name, _ := windows.UTF16PtrFromString("Preferred DropEffect")
	f, _, _ := procRegisterClipboardFormatW.Call(uintptr(unsafe.Pointer(name)))
	return &winClipboard{dropEffect: f}
}

// open opens the clipboard, retrying for a while: another program may hold it.
func (c *winClipboard) open() error {
	var err error
	for i := 0; i < 20; i++ {
		var r uintptr
		r, _, err = procOpenClipboard.Call(0)
		if r != 0 {
			return nil
		}
		time.Sleep(10 * time.Millisecond)
	}
	return fmt.Errorf("clipboard busy: %w", err)
}

func closeClipboard() { procCloseClipboard.Call() }

// globalFrom copies data into a new movable global block (handed to the clipboard).
func globalFrom(data []byte) (uintptr, error) {
	h, _, err := procGlobalAlloc.Call(gmemMoveable, uintptr(len(data)))
	if h == 0 {
		return 0, err
	}
	p, _, err := procGlobalLock.Call(h)
	if p == 0 {
		procGlobalFree.Call(h)
		return 0, err
	}
	procRtlMoveMemory.Call(p, uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)))
	procGlobalUnlock.Call(h)
	return h, nil
}

// setData puts one format on the open clipboard; on success the clipboard owns the block.
func setData(format uintptr, data []byte) error {
	h, err := globalFrom(data)
	if err != nil {
		return err
	}
	if r, _, err := procSetClipboardData.Call(format, h); r == 0 {
		procGlobalFree.Call(h)
		return err
	}
	return nil
}

// readData copies the data of one format from the open clipboard.
func readData(format uintptr) ([]byte, bool) {
	h, _, _ := procGetClipboardData.Call(format)
	if h == 0 {
		return nil, false
	}
	n, _, _ := procGlobalSize.Call(h)
	if n == 0 || n > maxClipBytes {
		return nil, false
	}
	p, _, _ := procGlobalLock.Call(h)
	if p == 0 {
		return nil, false
	}
	b := make([]byte, n)
	procRtlMoveMemory.Call(uintptr(unsafe.Pointer(&b[0])), p, n)
	procGlobalUnlock.Call(h)
	return b, true
}

func (c *winClipboard) setFiles(paths []string, cut bool) error {
	if err := c.open(); err != nil {
		return err
	}
	defer closeClipboard()
	if r, _, err := procEmptyClipboard.Call(); r == 0 {
		return err
	}
	if err := setData(cfHDrop, encodeDropFiles(paths)); err != nil {
		return err
	}
	if c.dropEffect != 0 {
		effect := uint32(dropEffectCopy | dropEffectLink) // what Explorer writes for a copy
		if cut {
			effect = dropEffectMove
		}
		b := make([]byte, 4)
		b[0], b[1], b[2], b[3] = byte(effect), byte(effect>>8), byte(effect>>16), byte(effect>>24)
		_ = setData(c.dropEffect, b)
	}
	// no text, as Explorer: Windows Terminal and the console paste the path of a file
	// copied as CF_HDROP, so Ctrl+V reaches gofm anyway
	return nil
}

func (c *winClipboard) files() ([]string, bool, error) {
	if r, _, _ := procIsClipboardFormatAvailable.Call(cfHDrop); r == 0 {
		return nil, false, nil
	}
	if err := c.open(); err != nil {
		return nil, false, err
	}
	defer closeClipboard()
	b, ok := readData(cfHDrop)
	if !ok {
		return nil, false, nil
	}
	paths := decodeDropFiles(b)
	cut := false
	if c.dropEffect != 0 {
		if e, ok := readData(c.dropEffect); ok && len(e) >= 4 {
			v := uint32(e[0]) | uint32(e[1])<<8 | uint32(e[2])<<16 | uint32(e[3])<<24
			cut = v&dropEffectMove != 0 && v&dropEffectCopy == 0
		}
	}
	return paths, cut, nil
}

func (c *winClipboard) setText(s string) error {
	if err := c.open(); err != nil {
		return err
	}
	defer closeClipboard()
	if r, _, err := procEmptyClipboard.Call(); r == 0 {
		return err
	}
	u := utf16.Encode([]rune(s + "\x00"))
	b := make([]byte, 2*len(u))
	for i, v := range u {
		b[2*i], b[2*i+1] = byte(v), byte(v>>8)
	}
	return setData(cfUnicodeText, b)
}

func (c *winClipboard) text() (string, error) {
	if r, _, _ := procIsClipboardFormatAvailable.Call(cfUnicodeText); r == 0 {
		return "", nil
	}
	if err := c.open(); err != nil {
		return "", err
	}
	defer closeClipboard()
	b, ok := readData(cfUnicodeText)
	if !ok {
		return "", nil
	}
	u := make([]uint16, 0, len(b)/2)
	for i := 0; i+1 < len(b); i += 2 {
		v := uint16(b[i]) | uint16(b[i+1])<<8
		if v == 0 {
			break
		}
		u = append(u, v)
	}
	return string(utf16.Decode(u)), nil
}

func (c *winClipboard) seq() uint32 {
	r, _, _ := procGetClipboardSequenceNumber.Call()
	return uint32(r)
}

func (c *winClipboard) clear(s uint32) {
	if c.seq() != s || c.open() != nil {
		return
	}
	defer closeClipboard()
	if c.seq() == s {
		procEmptyClipboard.Call()
	}
}
