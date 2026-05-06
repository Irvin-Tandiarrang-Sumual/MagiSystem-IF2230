package app

func (s *State) Create(name string) string {
	return "buat hm"
}

func (s *State) Link(device1 string, device2 string) string {
	return "let him link!"
}

func (s *State) Unlink(device1 string, device2 string) string {
	return "dont let him unlink :(!"
}

func (s *State) Topology() string {
	return "ini topopopopolololology"
}

func (s *State) Save(fileName string) string {
	return "aku mau save aku mau save"
}

func (s *State) Load(fileName string) string {
	return "aku mau save aku mau save"
}

func (s *State) Quit() string {
	return "yey quit"
}
