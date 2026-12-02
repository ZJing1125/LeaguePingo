package updatecheck

// The HTTPS download manifest is produced from the website checkout's full
// first-parent history. Legacy manifests without this optional field still use
// the bounded GitHub comparison; source publication dates never prove order.
func validSourceCommits(commit string, history []string) bool {
	if len(history) == 0 {
		return true
	}
	if len(history) > 512 || history[0] != commit {
		return false
	}
	seen := map[string]bool{}
	for _, sha := range history {
		if len(sha) != 40 || !commitPattern.MatchString(sha) || seen[sha] {
			return false
		}
		seen[sha] = true
	}
	return true
}

func (o *commitOrder) observe(entry *releaseEntry) {
	if entry != nil && len(entry.SourceCommits) > 0 && validSourceCommits(entry.Commit, entry.SourceCommits) {
		o.proofs = append(o.proofs, append([]string(nil), entry.SourceCommits...))
	}
}

func proofIndex(history []string, commit string) int {
	index := -1
	for i, sha := range history {
		if commitsMatch(sha, commit) {
			if index >= 0 {
				return -1
			}
			index = i
		}
	}
	return index
}

func (o *commitOrder) fromProof(base, head string) string {
	for _, history := range o.proofs {
		b, h := proofIndex(history, base), proofIndex(history, head)
		if b < 0 || h < 0 {
			continue
		}
		if b > h {
			return "ahead"
		}
		if b < h {
			return "behind"
		}
		return "identical"
	}
	return ""
}
