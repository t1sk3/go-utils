package stream_test

import (
	"fmt"
	"slices"

	"github.com/t1sk3/go-utils/collections/set"
	"github.com/t1sk3/go-utils/stream"
)

func ExampleGroupingBy() {
	users := stream.Of(user{"alice", 31, true}, user{"bob", 17, true}, user{"carol", 45, false})
	byActive := func(u user) bool { return u.Active }
	age := func(u user) int { return u.Age }

	fmt.Println(users.Collect(stream.GroupingBy(byActive, stream.Summing(age))))
	// Output: map[false:45 true:48]
}

func ExamplePartitioningBy() {
	parts := stream.Range(0, 5).Collect(stream.PartitioningBy(stream.IsEven[int], stream.Counting[int]()))
	fmt.Println(parts[true], parts[false])
	// Output: 3 2
}

func ExampleTeeing() {
	mean := stream.Of(2, 4, 9).Collect(stream.Teeing(
		stream.Summing(func(i int) int { return i }),
		stream.Counting[int](),
		func(sum, count int) int { return sum / count },
	))
	fmt.Println(mean)
	// Output: 5
}

// Collectors nest: each group is reduced by its own collector, which can itself group,
// filter or map.
func ExampleGroupingBy_nested() {
	type employee struct {
		Team, Role string
		Salary     int
		Active     bool
	}
	staff := stream.Of(
		employee{"api", "dev", 100, true},
		employee{"api", "dev", 120, true},
		employee{"ops", "sre", 90, false},
		employee{"web", "dev", 110, true},
		employee{"web", "design", 95, true},
	)
	team := func(e employee) string { return e.Team }
	role := func(e employee) string { return e.Role }
	salary := func(e employee) int { return e.Salary }
	active := func(e employee) bool { return e.Active }

	// Total salary per team and role.
	payroll := staff.Collect(stream.GroupingBy(team, stream.GroupingBy(role, stream.Summing(salary))))
	fmt.Println(payroll)

	// Active headcount per team, keeping teams whose count is zero.
	headcount := staff.Collect(stream.GroupingBy(team, stream.Filtering(active, stream.Counting[employee]())))
	fmt.Println(headcount)

	// The sorted, distinct roles of each team.
	roles := staff.Collect(stream.GroupingBy(team, stream.Mapping(role,
		stream.CollectingAndThen(stream.IntoSet[string](), func(s set.Set[string]) []string {
			return slices.Sorted(s.All())
		}))))
	fmt.Println(roles)
	// Output:
	// map[api:map[dev:220] ops:map[sre:90] web:map[design:95 dev:110]]
	// map[api:2 ops:0 web:2]
	// map[api:[dev] ops:[sre] web:[design dev]]
}
