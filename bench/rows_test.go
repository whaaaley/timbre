package main

import (
	"strings"
	"testing"
)

func TestTimedWellRefusesResultsWithNumbersMissing(t *testing.T) {
	for _, test := range []struct {
		name string
		text string
		want string
	}{
		{"every run passed", `{"results":[{"times":[0.1,0.2],"exit_codes":[0,0]}]}`, ""},
		{"no exit codes", `{"results":[{"times":[0.1,0.2]}]}`, "hyperfine gave 2 times and 0 exit codes for 2 runs of tool"},
		{"an empty list of exit codes", `{"results":[{"times":[0.1,0.2],"exit_codes":[]}]}`, "hyperfine gave 2 times and 0 exit codes for 2 runs of tool"},
		{"a time too few", `{"results":[{"times":[0.1],"exit_codes":[0,0]}]}`, "hyperfine gave 1 times and 2 exit codes for 2 runs of tool"},
		{"a command without a result", `{"results":[]}`, "hyperfine gave 0 results for 1 commands"},
		{"every run failed the same way", `{"results":[{"times":[0.1,0.2],"exit_codes":[1,1]}]}`, "tool did not pass the names each time: [1 1]"},
		{"one run failed", `{"results":[{"times":[0.1,0.2],"exit_codes":[0,2]}]}`, "tool did not pass the names each time: [0 2]"},
	} {
		t.Run(test.name, func(t *testing.T) {
			rows := []*row{{Tool: "tool"}}
			err := timedWell([]byte(test.text), 2, rows)
			if test.want != "" {
				if err == nil || err.Error() != test.want {
					t.Fatalf("got the error %v, want %s", err, test.want)
				}
				return
			}
			if err != nil {
				t.Fatalf("got the error %v", err)
			}
		})
	}
}

func TestARunEndsAsTheTimedOnesDid(t *testing.T) {
	timed := row{Tool: "tool"}
	if err := timed.endsAsTimed(0); err != nil {
		t.Errorf("a run that ended with 0 was refused: %v", err)
	}
	if err := timed.endsAsTimed(3); err == nil || !strings.Contains(err.Error(), "tool ended with 3") {
		t.Errorf("a run that ended with 3 gave %v", err)
	}
}

func TestKibOfReadsOneNumber(t *testing.T) {
	if got, err := kibOf([]byte("2048\n")); got != 2048 || err != nil {
		t.Errorf("got %v and %v", got, err)
	}
	if _, err := kibOf([]byte("Command exited with non-zero status 1\n2048\n")); err == nil {
		t.Error("a line of words was read as a number")
	}
}

func TestHyperfineArgsNameEachCommand(t *testing.T) {
	args := hyperfineArgs(40, "times.json", []*row{{Tool: "ours", command: "motto help"}, {Tool: "theirs", command: "other"}})
	for _, want := range [][]string{{"--runs", "40", "--export-json", "times.json"}, {"--command-name", "ours", "motto help", "--command-name", "theirs", "other"}} {
		if !strings.Contains(strings.Join(args, "|"), strings.Join(want, "|")) {
			t.Errorf("%q lacks %q", args, want)
		}
	}
}
