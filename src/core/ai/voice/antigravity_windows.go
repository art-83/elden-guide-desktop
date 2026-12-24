package voice

import (
	"encoding/binary"
	"golang.org/x/sys/windows"
	"net"
	"unsafe"
)

// Match the loopback TCP owner before sending microphone samples.
func ownsAudioSocket(conn net.Conn, pid int) bool {
	fn := windows.NewLazySystemDLL("iphlpapi.dll").NewProc("GetExtendedTcpTable")
	const tcpTableOwnerPIDAll = 5
	var size uint32
	fn.Call(0, uintptr(unsafe.Pointer(&size)), 0, windows.AF_INET, tcpTableOwnerPIDAll, 0)
	if size < 4 || size > 64<<20 {
		return false
	}
	data := make([]byte, size)
	ret, _, _ := fn.Call(uintptr(unsafe.Pointer(&data[0])), uintptr(unsafe.Pointer(&size)), 0, windows.AF_INET, tcpTableOwnerPIDAll, 0)
	if ret != 0 {
		return false
	}
	for rows, offset := binary.LittleEndian.Uint32(data), 4; rows > 0 && offset+24 <= len(data); rows, offset = rows-1, offset+24 {
		row := data[offset:]
		if int(binary.LittleEndian.Uint32(row[20:])) == pid && int(binary.BigEndian.Uint16(row[8:])) == conn.RemoteAddr().(*net.TCPAddr).Port && int(binary.BigEndian.Uint16(row[16:])) == conn.LocalAddr().(*net.TCPAddr).Port && net.IP(row[4:8]).Equal(conn.RemoteAddr().(*net.TCPAddr).IP) && net.IP(row[12:16]).Equal(conn.LocalAddr().(*net.TCPAddr).IP) {
			return true
		}
	}
	return false
}
