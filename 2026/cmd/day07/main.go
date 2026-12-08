package main

import (
	"flag"
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/gshipilov/advent-of-code/2026/utils"

	z3 "github.com/mitchellh/go-z3"
)

func main() {
	inputPath := flag.String("input", "inputs/day07.txt", "path to the puzzle input")
	flag.Parse()

	lines, err := utils.ReadLines(*inputPath)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Part 1:", part1(lines))
	fmt.Println("Part 2:", part2(lines))
}

func part1(lines []string) string {
	instructions := parseInstructions(lines)
	location := find(instructions, "SHOVEL")

	return fmt.Sprintf("%d,%d", location.x, location.y)
}

func find(instructions map[string]instruction, target string) exact {
	instruction, ok := instructions[target]
	if !ok {
		panic(fmt.Sprintf("invalid lookup: %s", target))
	}

	switch inst := instruction.(type) {
	case exact:
		return inst
	case diff:
		from := find(instructions, inst.from)
		newLoc := exact{
			location: target,
			x:        from.x + inst.dx,
			y:        from.y + inst.dy,
		}
		instructions[target] = newLoc
		return newLoc
	case between:
		left := find(instructions, inst.left)
		right := find(instructions, inst.right)
		newLoc := exact{
			location: target,
			x:        (left.x + right.x) / 2,
			y:        (left.y + right.y) / 2,
		}
		instructions[target] = newLoc
		return newLoc
	default:
		panic("invalid instruction")
	}
}

func parseInstructions(lines []string) map[string]instruction {
	instructions := make(map[string]instruction, len(lines))
	for _, line := range lines {
		instruction := parseInstruction(line)
		instructions[instruction.loc()] = instruction
	}

	return instructions
}

func parseInstructionList(lines []string) []instruction {
	instructions := make([]instruction, len(lines))
	for i, line := range lines {
		instructions[i] = parseInstruction(line)
	}

	return instructions
}

func parseInstruction(line string) instruction {
	if loc, coords, found := strings.Cut(line, " is at "); found {
		return parseExact(loc, coords)
	}
	if loc, rest, found := strings.Cut(line, " is between "); found {
		return parseBetween(loc, rest)
	}
	if loc, rest, found := strings.Cut(line, " is "); found {
		return parseDiff(loc, rest)
	}

	panic("invalid line")
}

func parseExact(loc, coords string) exact {
	x, y := parseCoords(coords)

	return exact{
		location: loc,
		x:        x,
		y:        y,
	}
}

func parseDiff(loc, rest string) diff {
	coords, from, found := strings.Cut(rest, " from ")
	if !found {
		panic("invalid diff")
	}

	dx, dy := parseCoords(coords)

	return diff{
		location: loc,
		from:     from,
		dx:       dx,
		dy:       dy,
	}
}

func parseCoords(chunk string) (int, int) {
	left, right, found := strings.Cut(chunk, ",")
	if !found {
		panic("invalid coords")
	}

	return utils.Must(strconv.Atoi(left)), utils.Must(strconv.Atoi(right))
}

func parseBetween(loc, rest string) between {
	left, right, found := strings.Cut(rest, " and ")
	if !found {
		panic("invalid between")
	}

	return between{
		location: loc,
		left:     left,
		right:    right,
	}
}

type instruction interface {
	loc() string
}

type exact struct {
	location string
	x        int
	y        int
}

func (e exact) loc() string {
	return e.location
}

type diff struct {
	location string
	from     string
	dx       int
	dy       int
}

func (d diff) loc() string {
	return d.location
}

type between struct {
	location string
	left     string
	right    string
}

func (b between) loc() string {
	return b.location
}

func part2(lines []string) string {
	config := z3.NewConfig()
	ctx := z3.NewContext(config)
	config.Close()
	defer ctx.Close()

	s := ctx.NewSolver()
	defer s.Close()

	sort := ctx.IntSort()

	vars := make(map[string]*z3.AST)
	getVar := func(name string) *z3.AST {
		if v, ok := vars[name]; ok {
			return v
		}
		v := ctx.Const(ctx.Symbol(name), sort)
		vars[name] = v
		return v
	}

	getPoint := func(name string) (*z3.AST, *z3.AST) {
		return getVar(fmt.Sprintf("%s_x", name)), getVar(fmt.Sprintf("%s_y", name))
	}

	instructions := parseInstructionList(lines)
	for _, instruction := range instructions {
		switch inst := instruction.(type) {
		case exact:
			px, py := getPoint(inst.location)
			// mult by 10 to get rid of representability problems.
			// some term ends up being fractional and go-z3 doesn't expose RealSort()
			s.Assert(px.Eq(ctx.Int(inst.x*10, sort)))
			s.Assert(py.Eq(ctx.Int(inst.y*10, sort)))
		case diff:
			px, py := getPoint(inst.location)
			rx, ry := getPoint(inst.from)

			s.Assert(px.Eq(rx.Add(ctx.Int(inst.dx*10, sort))))
			s.Assert(py.Eq(ry.Add(ctx.Int(inst.dy*10, sort))))
		case between:
			px, py := getPoint(inst.location)
			lx, ly := getPoint(inst.left)
			rx, ry := getPoint(inst.right)

			s.Assert(px.Mul(ctx.Int(2, sort)).Eq(lx.Add(rx)))
			s.Assert(py.Mul(ctx.Int(2, sort)).Eq(ly.Add(ry)))
		}
	}

	if v := s.Check(); v != z3.True {
		panic("unsolveable")
	}

	m := s.Model()
	assignments := m.Assignments()
	m.Close()

	return fmt.Sprintf("%d,%d", assignments["X_x"].Int()/10, assignments["X_y"].Int()/10)
}
