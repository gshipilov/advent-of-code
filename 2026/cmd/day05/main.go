package main

import (
	"fmt"
	"iter"
	"strconv"

	"github.com/gshipilov/advent-of-code/2026/utils"
)

func main() {
	buttons := []button{
		conv{'1', '9'},
		appendButton{7},
		appendButton{9},
		mult{5},
		bksp{},
		mult{9},
		oct{},
		div{3},
		conv{'0', '4'},
	}

	fmt.Println("Part 1:", part1(buttons))
	fmt.Println("Part 2:", part2(buttons))
}

func part1(buttons []button) int {
	seen := make(map[int]struct{})
	seen[0] = struct{}{}
	total := 0

	for buttonSet := range buttonStream(buttons) {
		acc := 0

		for _, button := range buttonSet {
			acc = button.push(acc)
		}

		if _, ok := seen[acc]; ok {
			continue
		}
		seen[acc] = struct{}{}
		total += acc
	}

	return total
}

func buttonStream(buttons []button) iter.Seq[[]button] {
	return func(yield func([]button) bool) {
		for _, b1 := range buttons {
			if !yield([]button{b1}) {
				return
			}

			for _, b2 := range buttons {
				if !yield([]button{b1, b2}) {
					return
				}

				for _, b3 := range buttons {
					if !yield([]button{b1, b2, b3}) {
						return
					}
				}
			}
		}
	}
}

func part2(buttons []button) int {
	total := 0
	seen := make(map[int]struct{})
	seen[0] = struct{}{}

	queue := []int{0}
	for len(queue) > 0 {
		acc := queue[0]
		queue = queue[1:]

		for _, button := range buttons {
			newAcc := button.push(acc)
			if _, ok := seen[newAcc]; ok {
				continue
			}

			if newAcc > 9999 {
				continue
			}

			seen[newAcc] = struct{}{}
			queue = append(queue, newAcc)
			total += newAcc
		}
	}

	return total
}

type button interface {
	push(acc int) int
}

// [A]
type appendButton struct {
	digit int
}

func (a appendButton) push(acc int) int {
	return acc*10 + a.digit
}

// [*A]
type mult struct {
	digit int
}

func (m mult) push(acc int) int {
	return acc * m.digit
}

// [/A]
type div struct {
	digit int
}

func (d div) push(acc int) int {
	return acc / d.digit
}

// [A->B]
type conv struct {
	from, to byte
}

func (c conv) push(acc int) int {
	s := []byte(strconv.Itoa(acc))

	for i, r := range s {
		if r == c.from {
			s[i] = c.to
		}
	}

	return utils.Must(strconv.Atoi(string(s)))
}

// [oct]
type oct struct{}

func (o oct) push(acc int) int {
	return utils.Must(strconv.Atoi(strconv.FormatInt(int64(acc), 8)))
}

// [bksp]
type bksp struct{}

func (b bksp) push(acc int) int {
	return acc / 10
}
