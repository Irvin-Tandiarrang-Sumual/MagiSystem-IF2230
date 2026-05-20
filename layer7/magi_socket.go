// /*
// Note:
// sebaiknya layer7 diselesaikan apabila layer2 - layer4 selesai, karena sangat bergantung
// */
// package layer7

// import (
// 	"magi/layer2"
// 	"magi/layer4"
// )

// type AddressFamily int
// type SocketType int

// const (
// 	AF_INET AddressFamily = 2
// )

// const (
// 	SOCK_STREAM SocketType = 1
// 	SOCK_DGRAM  SocketType = 2
// )

// type MagiSocket struct {
// 	node *layer2.Host

// 	family     AddressFamily
// 	typeSocket SocketType

// 	tcp *layer4.TCPSocket
// 	udp *layer4.UDPSocket
// }

// // Konstruktor
// func newSocket(node *layer2.Host, family AddressFamily, typeSocket SocketType) *MagiSocket {
// 	return nil

// }

// // Kelas fungsi
// func (e *MagiSocket) bind() {

// }

// func (e *MagiSocket) listen() {

// }

// func (e *MagiSocket) accept() {

// }

// func (e *MagiSocket) connect() {

// }

// func (e *MagiSocket) send() {

// }

// func (e *MagiSocket) recv() {

// }

// func (e *MagiSocket) close() {

// }
package layer7
