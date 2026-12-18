package main

import (
	"cmp"
	"log"
	"maps"
	"slices"
	"strings"
	"time"
)

func Part2(input string) int {
	defer func(t time.Time) {
		log.Println("time", time.Since(t))
	}(time.Now())

	queue := []Interval{{2026, 2026}}
	for _, line := range slices.Backward(strings.Split(input, "\n")) {
		x, y, op, cond := parseLine(line)

		items := make(map[Interval]bool, 0)
		for _, acc := range queue {
			item := Interval{acc.lo - x, acc.hi - x}
			if op == OperationSubtract {
				item = Interval{x - acc.lo, x - acc.hi}
			}
			if item.hi < item.lo {
				item.lo, item.hi = item.hi, item.lo
			}

			switch cond {
			case ConditionNone:
				items[item] = true
			case ConditionGt:
				if acc.hi <= y {
					items[acc] = true
				} else if acc.lo <= y {
					items[Interval{acc.lo, y}] = true
				}

				if item.lo > y {
					items[item] = true
				} else if item.hi > y {
					items[Interval{y + 1, item.hi}] = true
				}
			case ConditionLt:
				if acc.lo >= y {
					items[acc] = true
				} else if acc.hi >= y {
					items[Interval{y, acc.hi}] = true
				}

				if item.hi < y {
					items[item] = true
				} else if item.lo < y {
					items[Interval{item.lo, y - 1}] = true
				}
			default:
				panic("No matching condition")
			}
		}

		sorted := slices.Collect(maps.Keys(items))
		slices.SortFunc(sorted, func(a, b Interval) int {
			return cmp.Compare(a.lo, b.lo)
		})

		merged := []Interval{sorted[0]}
		for _, current := range sorted[1:] {
			prev := &merged[len(merged)-1]
			if current.lo <= prev.hi+1 {
				prev.hi = max(current.hi, prev.hi)
			} else {
				merged = append(merged, current)
			}
		}

		queue = merged
	}

	count := 0
	for _, interval := range queue {
		count += interval.hi - interval.lo + 1
	}

	return count
}
