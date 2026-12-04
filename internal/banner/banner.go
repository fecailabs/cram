package banner

import "fmt"

func Render(version string, color bool) string {
	art := "" +
		"  __ _ _ __ __ _ _ __ ___\n" +
		" / _` | '__/ _` | '_ ` _ \\\n" +
		"| (_| | | | (_| | | | | | |\n" +
		" \\__,_|_|  \\__,_|_| |_| |_|"
	if color {
		return fmt.Sprintf("\x1b[36m%s\x1b[0m  v%s\n\n", art, version)
	}
	return fmt.Sprintf("%s  v%s\n\n", art, version)
}
