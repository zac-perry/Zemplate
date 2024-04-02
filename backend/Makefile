# Default Makefile at the moment. Will add in testing, etc. at a later point
# Right now, when running make, this will fmt, lint, vet, build, and then run the program
# If you want to clean, run make clean. Or if you just want to do one command, run make $command
.DEFAULT_GOAL := run

fmt: 
	go fmt ./...

lint: fmt
	golint ./...

vet: fmt
	go vet ./...

build: vet
	go build -o bin/main cmd/api/main.go

run: build
	go run cmd/api/main.go

# Live Reload
watch:
	@if [ -x "$(GOPATH)/bin/air" ]; then \
	    "$(GOPATH)/bin/air"; \
		@echo "Watching...";\
	else \
	    read -p "air is not installed. Do you want to install it now? (y/n) " choice; \
	    if [ "$$choice" = "y" ]; then \
			go install github.com/cosmtrek/air@latest; \
	        "$(GOPATH)/bin/air"; \
				@echo "Watching...";\
	    else \
	        echo "You chose not to install air. Exiting..."; \
	        exit 1; \
	    fi; \
	fi

clean:
	go clean
	rm bin/main

.PHONY: fmt lint vet build run clean