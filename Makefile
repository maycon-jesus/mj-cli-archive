build:
	GOOS=windows GOARCH=amd64 go build -o ./dist/mj.exe ./cmd/main.go
	GOOS=linux GOARCH=amd64 go build -o ./dist/mj ./cmd/main.go
	git add .
	git commit -m "build"
	git push
dev-test:
	cat a.json | go run main.go sn post-install-fedora2