package build

import (
	"fmt"
	"os"
	"os/exec"
)

func Clone(tagName string) (webkitDir string, err error) {
	webkitDir = fmt.Sprintf("%s/WebKit", os.TempDir())
	err = os.RemoveAll(webkitDir)
	if err != nil {
		return
	}
	cloneCommand := exec.Command("git", "clone", "-b", tagName, "--depth", "1", "--filter=blob:none", "--sparse", "https://github.com/WebKit/WebKit.git", webkitDir)
	cloneCommand.Stdout = os.Stdout
	cloneCommand.Stderr = os.Stderr
	err = cloneCommand.Run()
	if err != nil {
		return
	}
	checkoutCommand := exec.Command("git", "sparse-checkout", "set", "Source/WebInspectorUI/UserInterface")
	checkoutCommand.Stdout = os.Stdout
	checkoutCommand.Stderr = os.Stderr
	checkoutCommand.Dir = webkitDir
	err = checkoutCommand.Run()
	if err != nil {
		return
	}
	return
}
