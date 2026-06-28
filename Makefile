.PHONY: test clean

SRCS := cmd/backup/main.go internal/backup/backup.go internal/fileutils/fileutils.go internal/rsyncparser/rsyncparser.go

backup: $(SRCS)
	go build -o backup ./cmd/backup

test:
	go test ./...

clean:
	rm -f backup
