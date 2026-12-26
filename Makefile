# [Prerequisite]
# - GNU Make and sed
# - NSIS must be installed.
# - Go must be installed

ARCH = x64
VERSION_FILE = VERSION
VERSION = $(shell cat $(VERSION_FILE))

SED = sed
MAKENSIS ?= makensis
GO = go
NSI_SRC = Install.tmpl.nsi
NSI_DST = Install.nsi
INSTALLER = BoxUtilsHelper-$(VERSION)-$(ARCH)-Setup.exe
EXE = boxutils-helper.exe
SRC = cache.go checks.go excel.go office.go preprocess.go boxutils-helper.go status.go status_windows.go
BUILD_OPTIONS = GOOS=windows GOARCH=amd64

.PHONY: all
all: $(INSTALLER)

$(INSTALLER): $(NSI_DST) $(EXE) boxutils-helper.json LICENSE
	"$(MAKENSIS)" $(NSI_DST)

$(EXE): $(SRC) report.html render.ps1 $(VERSION_FILE)
	$(BUILD_OPTIONS) $(GO) build -o $@ $(SRC)

$(NSI_DST): $(NSI_SRC) $(VERSION_FILE) Makefile
	$(SED)  -e s/__VERSION__/$(VERSION)/g -e s/__INSTALLER__/$(INSTALLER)/g < $(NSI_SRC) > $(NSI_DST)

.PHONY: clean
clean:
	-rm $(EXE) $(NSI_DST) $(INSTALLER)
