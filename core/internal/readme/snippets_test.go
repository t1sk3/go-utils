package readme

// This file holds every ```go block of README.md, each in a function whose parameters
// supply the names the snippet uses. TestSnippetsMatchREADME checks that the README
// and this file agree. When you change a snippet, change it in both places.

import (
	"errors"
	"os"

	"github.com/t1sk3/go-utils/core/constraints"
	"github.com/t1sk3/go-utils/core/optional"
	"github.com/t1sk3/go-utils/core/pair"
)

type User struct{ name string }

func (u User) Name() string { return u.name }

var ErrNotFound = errors.New("not found")

func optionalSection(findUser func(int) optional.Optional[User], id int) {
	port := optional.OfOk(os.LookupEnv("PORT")).OrElse("8080")
	name := findUser(id).Map(User.Name).OrElse("anonymous")
	u, err := findUser(id).OrElseErr(ErrNotFound)
	_, _, _, _ = port, name, u, err
}

func pairSection() {
	name, age := pair.Of("Ada", 36).Unpack()
	_, _ = name, age
}

func Clamp[T constraints.Number](v, lo, hi T) T { return max(lo, min(v, hi)) }

var _ = []any{optionalSection, pairSection, Clamp[int]}
