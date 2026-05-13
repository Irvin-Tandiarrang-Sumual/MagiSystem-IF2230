package layer2

type ARPCache struct {
	table map[string]string
	queue map[string][]byte
}
