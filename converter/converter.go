package converter

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"text/template"
)

type Coord struct {
	X       float64
	Y       float64
	Z       float64
	Element string
}

func ReadMol(input string) ([]string, error) {
	info, err := os.Stat(input)

	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("path does not exist: %s", input)
		}
		return nil, err
	}

	if info.IsDir() {
		return nil, fmt.Errorf("path is a directory: %s", input)
	}

	// read file content
	file, err := os.Open(input)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %s", input)
	}
	defer file.Close()

	// buffer
	scanner := bufio.NewScanner(file)
	var lines []string

	// read
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to read file: %s", input)
	}

	return lines, nil
}

func ParseCoords(lines []string) ([]Coord, error) {
	header := strings.Fields(lines[3])
	if header[len(header)-1] != "V2000" {
		return nil, fmt.Errorf("failed to read file: only V2000 MOL files are supported")
	}

	// number of atoms
	n, err := strconv.Atoi(header[0])
	if err != nil {
		return nil, fmt.Errorf("failed to parse file")
	}

	var coords []Coord
	for i := 4; i < n+4; i++ {
		coordLine := strings.Fields(lines[i])

		x, err := strconv.ParseFloat(coordLine[0], 64)
		if err != nil {
			return nil, fmt.Errorf("failed to parse file")
		}

		y, err := strconv.ParseFloat(coordLine[1], 64)
		if err != nil {
			return nil, fmt.Errorf("failed to parse file")
		}

		z, err := strconv.ParseFloat(coordLine[2], 64)
		if err != nil {
			return nil, fmt.Errorf("failed to parse file")
		}

		coord := Coord{
			X:       x,
			Y:       y,
			Z:       z,
			Element: coordLine[3],
		}
		coords = append(coords, coord)
	}
	return coords, nil
}

func BuildGjf(coords []Coord, functional string, basis string) (string, error) {
	const format = `%chk=mol.chk
# {{.Functional}}/{{.Basis}}

molecule

0 1
{{range .Coords}}{{.Element}} {{.X}} {{.Y}} {{.Z}}
{{end}}

`

	tmpl := template.Must(
		template.New("gjf").Parse(format),
	)

	data := struct {
		Functional string
		Basis      string
		Coords     []Coord
	}{
		Functional: functional,
		Basis:      basis,
		Coords:     coords,
	}

	var b strings.Builder

	if err := tmpl.Execute(&b, data); err != nil {
		return "", fmt.Errorf("failed build gjf")
	}

	return b.String(), nil
}

func WriteGjf(content string) error {
	if err := os.WriteFile("mol.gjf", []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}
	return nil
}

func Convert(input string, functional string, basis string) error {
	lines, err := ReadMol(input)
	coords, err := ParseCoords(lines)
	gjf, err := BuildGjf(coords, functional, basis)
	err = WriteGjf(gjf)
	return err
}
