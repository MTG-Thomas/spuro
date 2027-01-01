package sessions

import "github.com/MTG-Thomas/spuro/internal/model"

// Cached matches are inspection leads. They must never change the assessment.
func (g *UnknownGroup) addCachedMatches(snapshot *Result, repoScope string, groups []model.CriterionGroup) {
	if len(groups) == 0 || snapshot.Native == nil || repoScope == "" || snapshot.HostID == "" || g.HostID != snapshot.HostID {
		return
	}
	for n := range snapshot.Native.Repositories {
		repo := &snapshot.Native.Repositories[n]
		if g.HostID+"\x00"+repo.ID != repoScope || !repo.Complete || repo.ChangedDuringScan {
			continue
		}
		for _, group := range groups {
			for _, criterion := range group.Criteria {
				commit := cachedWitness(repo, criterion)
				if commit == nil {
					continue
				}
				g.Matches = append(g.Matches, IntentMatch{
					Kind:        "cached_" + criterion.Kind,
					RepoID:      repo.ID,
					CriterionID: criterion.ID,
					OID:         commit.OID,
					Reason:      "narrow predicate matches a normal-ref commit in the supplied native snapshot; scope/semantic completion not established",
					Evidence:    criterion.Evidence,
				})
			}
		}
	}
}

// cachedWitness uses only the recorded predicate. A cached patch match needs
// a patch ID even when the expected commit itself is on a normal ref.
func cachedWitness(repo *model.Repository, c model.CompletionCriterion) *model.Commit {
	if c.ExpectedObjectFormat != repo.ObjectFormat || !safeOID(c.ExpectedOID, repo.ObjectFormat) {
		return nil
	}
	switch c.Kind {
	case "commit_reachable":
		return firstNormalCommit(repo.Commits, func(commit *model.Commit) bool {
			return commit.OID == c.ExpectedOID
		})
	case "tree_represented":
		return firstNormalCommit(repo.Commits, func(commit *model.Commit) bool {
			return commit.TreeOID == c.ExpectedOID
		})
	case "patch_represented":
		// Preserve the last recorded patch if a snapshot repeats the target.
		var patch string
		for n := range repo.Commits {
			if repo.Commits[n].OID == c.ExpectedOID {
				patch = repo.Commits[n].PatchID
			}
		}
		if patch != "" {
			return firstNormalCommit(repo.Commits, func(commit *model.Commit) bool {
				return commit.PatchID == patch
			})
		}
	}
	return nil
}
