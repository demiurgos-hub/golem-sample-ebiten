// Package yard names the coordinates and limits shared by the two builds.
package yard

const (
	Width     = 640
	Height    = 360
	Hz        = 20
	Address   = "127.0.0.1:8114"
	Reach     = 134
	MinLine   = 56
	Slack     = 90
	MaxLine   = 124
	Break     = 156
	ScanTicks = 3 * Hz
	BuoyX     = 315
	BuoyY     = 103
)

var Mark = [9]string{
	"....#....",
	"...###...",
	"..##.##..",
	".##...##.",
	"##..#..##",
	".##...##.",
	"..##.##..",
	"...###...",
	"....#....",
}
