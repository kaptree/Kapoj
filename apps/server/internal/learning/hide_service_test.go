package learning_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kaptree/kapoj/apps/server/internal/learning"
	"github.com/kaptree/kapoj/apps/server/internal/problem"
)

func TestHidePathProblemsRequiresOwnership(t *testing.T) {
	e := newPathEnv(t)
	ctx := context.Background()
	authorView := viewerFor(e.author)
	otherView := viewerFor(e.other)

	ownA := e.addProblemFor(t, "hide-own-a", true, e.author.ID)
	ownB := e.addProblemFor(t, "hide-own-b", true, e.author.ID)
	path := e.createPath(t, authorView, learning.PathInput{Title: "隐藏路线", IsPublic: boolPtr(true)})
	e.createNode(t, authorView, path.ID, learning.NodeInput{
		Title: "节点", ProblemIDs: []int64{ownA.ID, ownB.ID},
	})

	count, err := e.svc.HidePathProblems(ctx, authorView, path.ID)
	require.NoError(t, err)
	assert.EqualValues(t, 2, count)

	for _, id := range []int64{ownA.ID, ownB.ID} {
		var p problem.Problem
		require.NoError(t, e.db.First(&p, id).Error)
		assert.False(t, p.IsPublic)
	}

	// Repeated hiding reports zero newly hidden problems.
	count, err = e.svc.HidePathProblems(ctx, authorView, path.ID)
	require.NoError(t, err)
	assert.Zero(t, count)

	// The path still exposes hidden problems to its audience.
	tree, err := e.svc.Tree(ctx, otherView, path.ID)
	require.NoError(t, err)
	require.Len(t, tree.Nodes, 1)
	assert.Len(t, tree.Nodes[0].Problems, 2)
}

func TestHidePathProblemsRejectsOthersAndMissing(t *testing.T) {
	e := newPathEnv(t)
	ctx := context.Background()
	authorView := viewerFor(e.author)

	own := e.addProblemFor(t, "hide-mixed-own", true, e.author.ID)
	other := e.addProblemFor(t, "hide-mixed-other", true, e.other.ID)
	path := e.createPath(t, authorView, learning.PathInput{Title: "混合路线"})
	e.createNode(t, authorView, path.ID, learning.NodeInput{
		Title: "节点", ProblemIDs: []int64{own.ID, other.ID},
	})

	_, err := e.svc.HidePathProblems(ctx, authorView, path.ID)
	appErr := requireAppError(t, err, 400, 40001)
	assert.Contains(t, appErr.Message, "他人")

	// Nothing changed when ownership validation fails.
	var ownRow, otherRow problem.Problem
	require.NoError(t, e.db.First(&ownRow, own.ID).Error)
	require.NoError(t, e.db.First(&otherRow, other.ID).Error)
	assert.True(t, ownRow.IsPublic)
	assert.True(t, otherRow.IsPublic)

	missingPath := e.createPath(t, authorView, learning.PathInput{Title: "缺失路线"})
	e.addNode(t, missingPath.ID, 999999)
	_, err = e.svc.HidePathProblems(ctx, authorView, missingPath.ID)
	requireAppError(t, err, 400, 40001)

	_, err = e.svc.HidePathProblems(ctx, viewerFor(e.other), path.ID)
	requireAppError(t, err, 404, 40400)
}
