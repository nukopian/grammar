module example.com/query

go 1.25.0

replace github.com/nukopian/grammar => ../../..

require (
	github.com/alecthomas/participle/v2 v2.1.4
	github.com/nukopian/grammar v0.0.0
)

require (
	github.com/dlclark/regexp2 v1.12.0 // indirect
	github.com/nukopian/scalar v0.6.8 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	golang.org/x/text v0.41.0 // indirect
)
