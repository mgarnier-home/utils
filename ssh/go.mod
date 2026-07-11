module github.com/mgarnier11/utils/ssh

go 1.26.0

require (
	github.com/mgarnier11/utils/common v0.0.0
	github.com/pkg/sftp v1.13.10
	golang.org/x/crypto v0.54.0
)

require (
	github.com/go-ping/ping v1.2.0 // indirect
	github.com/google/uuid v1.2.0 // indirect
	github.com/joho/godotenv v1.5.1 // indirect
	github.com/kr/fs v0.1.0 // indirect
	golang.org/x/net v0.56.0 // indirect
	golang.org/x/sync v0.0.0-20210220032951-036812b2e83c // indirect
	golang.org/x/sys v0.47.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace github.com/mgarnier11/utils/common => ../common
