run:
	PORT=8080 go run main.go

test:
	go test ./...

curl-validate:
	curl -s -F "files[]=@./data/good.csv" -F "files[]=@./data/bad.csv" "http://localhost:8080/v1/imports?mode=validate"

curl-convert:
	curl -s -F "files[]=@./data/good.csv" -F "files[]=@./data/bad.csv" "http://localhost:8080/v1/imports?mode=convert" -H "Accept: application/x-ndjson"

curl-process:
	curl -s -F "files[]=@./data/good.csv" -F "files[]=@./data/bad.csv" "http://localhost:8080/v1/imports?mode=process" -H "Accept: application/x-ndjson"
