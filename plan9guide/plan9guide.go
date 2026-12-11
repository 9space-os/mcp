// Package plan9guide is what an agent has to know to work on a 9front
// (Plan 9) system, for its instructions or system prompt: the shell, the
// tools, the files that are not files. 9front-mcp's instructions and keen's
// system prompt (tools/keen) both carry it; what is particular to each (its
// tools' names) they add themselves.
package plan9guide

// Text: one line per point, each starting with "- ".
const Text = `- The shell is rc(1), Plan 9's: no bash, no sh syntax. if(...) and for(i in ...) take
  braces, quoting is '...' only ('' inside is a quote), $status is a string ('' is success),
  >[2=1] sends stderr to stdout, ` + "`" + `{cmd} substitutes, a list is (a b c), ~ matches.
- The tools are Plan 9's: mk not make, walk instead of find, grep has no -r, ls -l, cat, sed,
  awk, 6c/8c/7c (kencc) or gcc, clang, go and rustc/cargo where installed. Git is 9front's
  git(1), a command per action: git/add, git/commit, git/diff, git/log, git/branch, git/pull.
- Every process has its own name space: bind and mount change what a path names for it and its
  children only. /bin is a union of /$objtype/bin and /rc/bin.
- Synthetic files (/dev, /proc, /net, /srv, /env, /mnt) are served by programs and the kernel:
  reading one can block or have effects; do not search or copy them as a whole.
- There are no symbolic links and no shared libraries (programs link statically).`
