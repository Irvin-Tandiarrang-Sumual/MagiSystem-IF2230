TARGET = magi

all: build

build:
	go build -o $(TARGET) main.go

run:
	go run main.go

clean:
	rm -f $(TARGET)

.PHONY: all build run clean