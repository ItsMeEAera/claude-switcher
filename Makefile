.PHONY: build install clean

build:
	go build -o claude-switcher .

install: build
	cp claude-switcher /usr/local/bin/

clean:
	rm -f claude-switcher
