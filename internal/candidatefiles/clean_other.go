//go:build !windows

package candidatefiles

func Clean(_ string, p Plan) Report {
	return Report{Commit: p.Commit, State: "preserved", Reason: "unsupported-host"}
}
