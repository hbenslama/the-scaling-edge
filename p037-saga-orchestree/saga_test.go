package saga

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"
)

func step(name string, fail, undoFail bool, trace *[]string) Step {
	return Step{
		Name: name,
		Do: func(context.Context) error {
			*trace = append(*trace, "do "+name)
			if fail {
				return errors.New("refusé")
			}
			return nil
		},
		Undo: func(context.Context) error {
			*trace = append(*trace, "undo "+name)
			if undoFail {
				return errors.New("indisponible")
			}
			return nil
		},
	}
}

func noLog(string, string) {}

func TestCompensateInReverse(t *testing.T) {
	var tr []string
	err := Run(context.Background(), []Step{
		step("a", false, false, &tr), step("b", false, false, &tr), step("c", true, false, &tr),
	}, noLog)
	want := []string{"do a", "do b", "do c", "undo b", "undo a"}
	if err == nil || !reflect.DeepEqual(tr, want) {
		t.Fatal(tr, err)
	}
}

func TestSuccess(t *testing.T) {
	var tr []string
	if err := Run(context.Background(), []Step{step("a", false, false, &tr)}, noLog); err != nil {
		t.Fatal(err)
	}
}

func TestCompensationFailure(t *testing.T) {
	var tr []string
	var log []string
	err := Run(context.Background(), []Step{
		step("a", false, true, &tr), step("b", true, false, &tr),
	}, func(s, st string) { log = append(log, fmt.Sprint(s, ":", st)) })
	if !errors.Is(err, ErrCompensationFailed) || log[len(log)-1] != "a:compensation en échec" {
		t.Fatal(err, log)
	}
}
