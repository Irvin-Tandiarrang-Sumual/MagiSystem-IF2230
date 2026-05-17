// gtw si isinya apa tp perlu structnya

package layer2

const (
	AccessMode = "access"
	TrunkMode  = "trunk"
)

type VlanConfig struct {
	Mode   string
	VlanID int
}
