package learning

import (
	"context"

	"github.com/kaptree/kapoj/apps/server/internal/httpx"
)

// HidePathProblems hides every problem referenced by this path, but only when
// the whole path is owned by the caller. Hidden problems remain visible through
// the path; this only removes them from the public problem library.
func (s *Service) HidePathProblems(ctx context.Context, v Viewer, pathID int64) (int64, error) {
	path, err := s.writablePath(ctx, v, pathID)
	if err != nil {
		return 0, err
	}
	nodes, err := s.repo.ListNodes(ctx, path.ID)
	if err != nil {
		return 0, err
	}
	ids := uniqueProblemIDs(nodes)
	if len(ids) == 0 {
		return 0, nil
	}
	states, err := s.repo.ProblemStates(ctx, ids)
	if err != nil {
		return 0, err
	}
	for _, id := range ids {
		state, ok := states[id]
		if !ok {
			return 0, httpx.ErrValidation("题目不存在")
		}
		if state.CreatedBy != v.UserID {
			return 0, httpx.ErrValidation("路线包含他人创建的题目，无法一键隐藏")
		}
	}
	return s.repo.HideProblems(ctx, v.UserID, ids)
}
