module github.com/mgarnier11/utils/version

go 1.26.0

require (
	github.com/gorilla/mux v1.8.1
	github.com/mgarnier11/utils/common v0.0.0
)

require (
	github.com/go-ping/ping v1.2.0 // indirect
	github.com/google/uuid v1.2.0 // indirect
	github.com/joho/godotenv v1.5.1 // indirect
	golang.org/x/net v0.0.0-20210316092652-d523dce5a7f4 // indirect
	golang.org/x/sync v0.0.0-20210220032951-036812b2e83c // indirect
	golang.org/x/sys v0.42.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace github.com/mgarnier11/utils/logger => ../logger

replace github.com/mgarnier11/utils/common => ../common
