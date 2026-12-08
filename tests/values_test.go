package tests

import (
	"fmt"
	"os"
	"testing"

	"github.com/chapgx/rhombifer"
)

func TestCommandValues(t *testing.T) {
	r := rhombifer.Root()
	cmd := &rhombifer.Command{
		Name: "cmd", ShortDesc: "im a command", Run: func(args ...string) error {
			cmd, e := r.CheckSubCommand("cmd")
			if e != nil {
				return e
			}

			fmt.Println(cmd.Values, len(cmd.Values))
			return nil
		},
	}
	cmd.AddFlags(
		rhombifer.NewFlag("fiji", "im foo").SetRequired().SetShortFormat("f"),
		rhombifer.NewFlag("bar", "im bar").SetShortFormat("b").SetValuesRequired(),
	)
	r.AddSubs(cmd)

	os.Args = []string{"sample", "cmd", "--fiji", "~/hello/world_file.txt", "picadillo"}
	e := rhombifer.Start()
	if e != nil {
		t.Fatal(e)
	}
}
