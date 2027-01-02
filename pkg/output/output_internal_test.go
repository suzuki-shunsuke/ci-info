package output

import (
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/suzuki-shunsuke/ci-info/v2/pkg/domain"
	"github.com/suzuki-shunsuke/ci-info/v2/pkg/github"
)

func Test_nonPREnv(t *testing.T) {
	t.Parallel()
	params := domain.Params{
		Prefix: "CI_INFO_",
		Owner:  "suzuki-shunsuke",
		Repo:   "foo",
	}
	s := NonPREnv(&params)
	exp := `export CI_INFO_HAS_ASSOCIATED_PR=false
export CI_INFO_IS_PR=false
export CI_INFO_REPO_OWNER=suzuki-shunsuke
export CI_INFO_REPO_NAME=foo`
	if s != exp {
		t.Fatalf("wanted %s, got %s", exp, s)
	}
}

func Test_prEnv(t *testing.T) {
	t.Parallel()
	s := PREnv("CI_INFO_", "/tmp/ci-info_yoo", false, "suzuki-shunsuke", "foo", &github.PullRequest{
		Number: new(10),
		Merged: new(true),
		Base: &github.PullRequestBranch{
			Ref: new("dev"),
		},
		Head: &github.PullRequestBranch{
			Ref: new("feature-branch"),
		},
		User: &github.User{
			Login: new("octocat"),
		},
	})
	exp := `export CI_INFO_IS_PR=false
export CI_INFO_HAS_ASSOCIATED_PR=true
export CI_INFO_PR_NUMBER=10
export CI_INFO_BASE_REF=dev
export CI_INFO_HEAD_REF=feature-branch
export CI_INFO_PR_AUTHOR=octocat
export CI_INFO_PR_MERGED=true
export CI_INFO_TEMP_DIR=/tmp/ci-info_yoo
export CI_INFO_REPO_OWNER=suzuki-shunsuke
export CI_INFO_REPO_NAME=foo`
	if s != exp {
		t.Fatalf("wanted %s, got %s", exp, s)
	}
}

// evalEnv evaluates script with sh and returns the values of the given environment variables.
func evalEnv(t *testing.T, script string, names ...string) []string {
	t.Helper()
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh isn't found")
	}
	args := append([]string{"-c", `eval "$1"; shift; for name; do printenv "$name"; printf '\0'; done`, "sh", script}, names...)
	out, err := exec.CommandContext(t.Context(), sh, args...).CombinedOutput()
	if err != nil {
		t.Fatalf("evaluate the output: %v: %s", err, out)
	}
	// printenv adds a newline to each value.
	values := strings.Split(string(out), "\n\x00")
	return values[:len(values)-1]
}

func Test_nonPREnv_eval(t *testing.T) {
	t.Parallel()
	exp := []string{"own'er", "$(echo repo)"}
	s := NonPREnv(&domain.Params{
		Prefix: "CI_INFO_",
		Owner:  exp[0],
		Repo:   exp[1],
	})
	got := evalEnv(t, s, "CI_INFO_REPO_OWNER", "CI_INFO_REPO_NAME")
	if !slices.Equal(got, exp) {
		t.Fatalf("wanted %q, got %q", exp, got)
	}
}

func Test_prEnv_eval(t *testing.T) {
	t.Parallel()
	exp := []string{
		"base;echo 'foo'",
		"feat/$(echo foo)`echo bar`",
		"renovate[bot]&",
		"/tmp/my dir\n\\foo",
		`own"er`,
		"repo|cat",
	}
	s := PREnv("CI_INFO_", exp[3], true, exp[4], exp[5], &github.PullRequest{
		Number: new(10),
		Merged: new(true),
		Base: &github.PullRequestBranch{
			Ref: &exp[0],
		},
		Head: &github.PullRequestBranch{
			Ref: &exp[1],
		},
		User: &github.User{
			Login: &exp[2],
		},
	})
	got := evalEnv(t, s,
		"CI_INFO_BASE_REF", "CI_INFO_HEAD_REF", "CI_INFO_PR_AUTHOR",
		"CI_INFO_TEMP_DIR", "CI_INFO_REPO_OWNER", "CI_INFO_REPO_NAME")
	if !slices.Equal(got, exp) {
		t.Fatalf("wanted %q, got %q", exp, got)
	}
}
