.PHONY: build install clean

PREFIX ?= $(HOME)/.local
BINDIR ?= $(PREFIX)/bin

build:
	go build -o claude-switcher .

install: build
	mkdir -p $(BINDIR)
	cp claude-switcher $(BINDIR)/claude-switcher

clean:
	rm -f claude-switcher
