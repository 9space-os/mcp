//go:build !plan9

package main

// diskGuard: only Plan 9 has driver masks; elsewhere the disks are as the
// user's rights leave them.
func diskGuard() (string, []string, error) {
	return "", nil, nil
}
