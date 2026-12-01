.PHONY: test build

test:
	mkdir -p build/classes build/test-classes
	javac --release 21 -d build/classes Plugin.java
	javac --release 21 -cp build/classes -d build/test-classes PluginTest.java
	java -cp build/classes:build/test-classes PluginTest

build:
	mkdir -p build/classes
	javac --release 21 -d build/classes Plugin.java
	jar --create --file plugin.jar --main-class Plugin -C build/classes .
