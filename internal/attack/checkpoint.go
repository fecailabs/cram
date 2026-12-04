package attack

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func loadCheckpoint(path string) (int, []Found, bool) {
	file, err := os.Open(path)
	if err != nil {
		return 0, nil, false
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
	if !scanner.Scan() {
		return 0, nil, false
	}
	watermark, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
	if err != nil {
		return 0, nil, false
	}
	var found []Found
	for scanner.Scan() {
		line := scanner.Text()
		if user, pass, ok := strings.Cut(line, "\t"); ok {
			found = append(found, Found{User: user, Pass: pass})
		}
	}
	return watermark, found, true
}

func saveCheckpoint(path string, watermark int, found []Found) {
	temporary := path + ".tmp"
	file, err := os.Create(temporary)
	if err != nil {
		return
	}
	writer := bufio.NewWriter(file)
	fmt.Fprintln(writer, watermark)
	for _, credential := range found {
		fmt.Fprintf(writer, "%s\t%s\n", credential.User, credential.Pass)
	}
	writer.Flush()
	file.Close()
	os.Rename(temporary, path)
}
