STEAMPIPE_INSTALL_DIR ?= ~/.steampipe
BUILD_TAGS = netgo
install:
	go build -o $(STEAMPIPE_INSTALL_DIR)/plugins/local/datacircle/datacircle.plugin -tags "${BUILD_TAGS}" *.go
	mkdir -p $(STEAMPIPE_INSTALL_DIR)/config
	test -f $(STEAMPIPE_INSTALL_DIR)/config/datacircle.spc || cp config/datacircle.spc $(STEAMPIPE_INSTALL_DIR)/config/
