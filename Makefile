export
EVALTEST_UPDATE=0
SNAPSHOT_UPDATE=0

run:
	gotest -v -failfast ./...
	cd mysql && gotest -v -failfast ./...
	cd postgres && gotest -v -failfast ./...

diff:
	git diff -U0 -I Created -I Date -I created -I Host -I Referer | git apply --cached --unidiff-zero
