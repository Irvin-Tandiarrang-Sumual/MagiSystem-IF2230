package errs

import (
	"errors"
	"fmt"
)

// PrintError prints an error message with [Error] prefix
func PrintError(msg string) {
	fmt.Printf("[Error] %s\n", msg)
}

// PrintUsageError prints a usage error message
func PrintUsageError(msg string) {
	fmt.Printf("[Error] %s\n", msg)
}

// PrintErrorf prints a formatted error message
func PrintErrorf(format string, args ...interface{}) {
	fmt.Printf("[Error] "+format+"\n", args...)
}

/*
pakai method errors.Is untuk pengecekan spesifik nantinya
*/
var (
	InvalidNodeType           = errors.New("Tipe node tidak valid")
	NodeAlreadyExists         = errors.New("Sudah terdapat node dengan nama itu")
	ErrNodeNotFound           = errors.New("Node tidak ditemukan")
	ErrInterfaceNotFound      = errors.New("Interface atau port tidak ditemukan pada perangkat tersebut")
	ErrPortOccupied           = errors.New("Port sudah terhubung dengan kabel lain")
	ErrLinkNotFound           = errors.New("Tidak ada kabel yang menghubungkan kedua port tersebut")
	ErrInvalidInterfaceAmount = errors.New("Jumlah interface tambahan harus lebih dari 0")
	ErrDynamicInterfaceHost   = errors.New("Tidak bisa menambahkan interface secara dinamis pada Host/PC")
	ErrInvalidCIDRFormat      = errors.New("Format IP harus CIDR (contoh: 192.168.1.1/24)")

	// UDP/TCP errors
	ErrInvalidUDPLength    = errors.New("[UDP] Panjang UDP segment tidak valid")
	ErrInvalidTCPLength    = errors.New("[TCP] Panjang TCP segment tidak valid")
	ErrSocketNotBound      = errors.New("[TCP] Socket tidak terikat pada IP dan port")
	ErrSocketClosed        = errors.New("[TCP] Socket sudah ditutup")
	ErrSocketNotClosed     = errors.New("[TCP] Socket harus dalam status CLOSED untuk connect")
	ErrNoDatagram          = errors.New("[UDP] Tidak ada datagram untuk diterima")
	ErrPortMismatch        = errors.New("[TCP] Destination port tidak cocok dengan port yang terikat pada socket")
	ErrQueueFull           = errors.New("[UDP] Receive queue penuh, tidak bisa menerima datagram baru")
	ErrDataNotEstablished  = errors.New("[TCP] Data hanya bisa dikirim dalam status ESTABLISHED")
	ErrNotReceiveableState = errors.New("[TCP] Tidak dalam state yang dapat menerima data")
	ErrNoDataAvailable     = errors.New("[TCP] Tidak ada data yang tersedia")
	ErrCannotClose         = errors.New("[TCP] Tidak dapat menutup socket dari state saat ini")
	ErrPortAlreadyInUse    = errors.New("[TCP] Port sudah digunakan oleh socket lain")
	ErrTCPSegmentTooShort  = errors.New("[TCP] TCP segment terlalu pendek")
	ErrUDPSegmentTooShort  = errors.New("[UDP] UDP segment terlalu pendek")
)
