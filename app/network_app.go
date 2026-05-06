package app

/*
Notes: masih belom tahu si perlu return atau engga h3h3
*/

func (s *State) Ping(hostName string, targetIp string) string {
	return "hai"
}

func (s *State) TraceRoute(hostName string, targetIp string) string {
	return "hai 2"
}

func (s *State) TcpConnect(hostName string, targetIp string, portNumber int) string {
	return "hai 3"
}

func (s *State) HttpGet(hostName string, url string) string {
	return "hai 4"
}

func (s *State) HttpServerStart(hostName string, fileName string) string {
	return "hai 5"
}

func (s *State) HttpServerStop(hostName string) string {
	return "hai 6"
}

func (s *State) DhcpDiscover(hostName string) string {
	return "hai 7"
}
