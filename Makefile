.PHONY: test clean

SRCS := cmd/backup/main.go internal/backup/backup.go

backup: $(SRCS)
	go build -o backup ./cmd/backup

test:
	go test ./...

clean:
	rm -f backup
