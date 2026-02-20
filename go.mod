module github.com/alextanhongpin/snapshot

go 1.26.0

require (
	github.com/alextanhongpin/snapshot/pg v0.0.0
	github.com/google/go-cmp v0.7.0
	golang.org/x/tools v0.42.0
)

require go.yaml.in/yaml/v4 v4.0.0-rc.4

require (
	github.com/pganalyze/pg_query_go/v6 v6.2.2 // indirect
	google.golang.org/protobuf v1.31.0 // indirect
)

replace github.com/alextanhongpin/snapshot/pg => ./pg
