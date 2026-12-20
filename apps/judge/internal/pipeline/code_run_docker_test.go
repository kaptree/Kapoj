package pipeline_test

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kaptree/kapoj/apps/judge/internal/db"
	"github.com/kaptree/kapoj/apps/judge/internal/model"
	"github.com/kaptree/kapoj/apps/judge/internal/pipeline"
	"github.com/kaptree/kapoj/apps/judge/internal/sandbox"
	"github.com/kaptree/kapoj/apps/judge/internal/storage"
	"github.com/kaptree/kapoj/apps/judge/internal/testutil"
)

// TestCodeRunPipelineWithDocker exercises the real Docker sandbox for online
// runs across all supported languages and verdicts. It is opt-in because it
// requires Docker and the judge images.
func TestCodeRunPipelineWithDocker(t *testing.T) {
	if os.Getenv("KAPOJ_DOCKER_TESTS") != "1" {
		t.Skip("KAPOJ_DOCKER_TESTS is not 1; skipping Docker code-run test")
	}
	pool := testutil.PG(t)
	repo := db.New(pool)
	store, err := storage.NewLocal(t.TempDir())
	require.NoError(t, err)
	sb := sandbox.NewDocker("docker", map[string]string{
		"c": "gcc:14", "cpp": "gcc:14", "python3": "python:3.12-slim",
		"java": "eclipse-temurin:21-jdk", "go": "golang:1.26",
	})
	ctx := context.Background()
	sb.Sweep(ctx)
	t.Cleanup(func() { sb.Sweep(context.Background()) })
	pipe := pipeline.New(repo, store, sb, nil)

	user := testutil.InsertUser(t, pool)
	problem := testutil.InsertProblem(t, pool, "traditional", 1500, 128, "")
	samples, err := json.Marshal([]model.Sample{{Input: "1 2\n", Output: "3\n"}})
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `UPDATE problems SET samples_json = $1::jsonb WHERE id = $2`, string(samples), problem)
	require.NoError(t, err)

	run := func(language, mode, code, stdin string) codeRunRow {
		id := testutil.InsertCodeRun(t, pool, user, problem, language, mode, code, stdin)
		require.NoError(t, pipe.RunCodeRun(ctx, id))
		return readCodeRun(t, pool, id)
	}

	t.Run("cpp custom", func(t *testing.T) {
		got := run("cpp", "custom", `#include <iostream>
int main(){int a,b;std::cin>>a>>b;std::cout<<a+b<<"\n";}`, "1 2\n")
		assert.Equal(t, "accepted", got.Status, got.ErrorMessage)
		assert.Equal(t, "3\n", got.Result.Output)
	})
	t.Run("python3 custom", func(t *testing.T) {
		got := run("python3", "custom", "a,b=map(int,input().split())\nprint(a+b)\n", "1 2\n")
		assert.Equal(t, "accepted", got.Status, got.ErrorMessage)
		assert.Equal(t, "3\n", got.Result.Output)
	})
	t.Run("java custom", func(t *testing.T) {
		got := run("java", "custom", `import java.util.Scanner;
public class Main { public static void main(String[] args) { Scanner s = new Scanner(System.in); System.out.println(s.nextInt() + s.nextInt()); } }`, "1 2\n")
		assert.Equal(t, "accepted", got.Status, got.ErrorMessage)
		assert.Equal(t, "3\n", got.Result.Output)
	})
	t.Run("go custom", func(t *testing.T) {
		got := run("go", "custom", `package main
import "fmt"
func main() { var a,b int; fmt.Scan(&a,&b); fmt.Println(a+b) }`, "1 2\n")
		assert.Equal(t, "accepted", got.Status, got.ErrorMessage)
		assert.Equal(t, "3\n", got.Result.Output)
	})
	t.Run("sample pass and wrong answer", func(t *testing.T) {
		got := run("cpp", "sample", `#include <iostream>
int main(){int a,b;std::cin>>a>>b;std::cout<<a+b<<"\n";}`, "")
		assert.Equal(t, "accepted", got.Status, got.ErrorMessage)
		require.Len(t, got.Result.Cases, 1)
		assert.Equal(t, "accepted", string(got.Result.Cases[0].Status))

		got = run("cpp", "sample", `#include <iostream>
int main(){int a,b;std::cin>>a>>b;std::cout<<a-b<<"\n";}`, "")
		assert.Equal(t, "wrong_answer", got.Status)
		require.Len(t, got.Result.Cases, 1)
		assert.Equal(t, "wrong_answer", string(got.Result.Cases[0].Status))
	})
	t.Run("compile error", func(t *testing.T) {
		got := run("cpp", "custom", `int main({`, "")
		assert.Equal(t, "compile_error", got.Status)
		assert.NotEmpty(t, got.ErrorMessage)
	})
	t.Run("runtime error", func(t *testing.T) {
		got := run("cpp", "custom", `int main(){return 1;}`, "")
		assert.Equal(t, "runtime_error", got.Status)
	})
	t.Run("time limit", func(t *testing.T) {
		got := run("cpp", "custom", `int main(){for(;;);}`, "")
		assert.Equal(t, "time_limit_exceeded", got.Status)
	})
	t.Run("memory limit", func(t *testing.T) {
		got := run("cpp", "custom", `#include <cstdlib>
#include <cstring>
int main(){for(;;){char*p=(char*)malloc(16<<20);memset(p,1,16<<20);}}`, "")
		assert.Equal(t, "memory_limit_exceeded", got.Status)
	})
	t.Run("output limit", func(t *testing.T) {
		got := run("cpp", "custom", `#include <cstdio>
int main(){for(int i=0;i<1024*1024;i++) putchar('a');}`, "")
		assert.Equal(t, "wrong_answer", got.Status)
		assert.True(t, got.Result.OutputTruncated)
		assert.LessOrEqual(t, len(got.Result.Output), 64<<10)
	})
}
