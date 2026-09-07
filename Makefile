run:
	gotest -v -failfast ./...

diff:
	git diff -U0 -I Created -I Date -I created -I Host -I Referer | git apply --cached --unidiff-zero
