.PHONY: build run clean

build:
	gcc -o example example.c -L../../dist/ -lcommonlibrary -I../../dist/ -pthread

run:
	LD_LIBRARY_PATH=../../dist/ ./example

clean:
	rm example
