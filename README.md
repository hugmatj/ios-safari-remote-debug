# ios-safari-remote-debug

A remote debugger for iOS Safari- that you can run on a remote server!

<video width="432" height="243" src="https://git.gay/besties/ios-safari-remote-debug/raw/branch/main/demo/demo.mp4" type="video/mp4" controls></video>

You will need to run an install of [ios_webkit_debug_proxy](https://github.com/google/ios-webkit-debug-proxy/) on the device you'll be accessing the debugger from. You'll need to be connected over a cable to an iPhone, and be navigated to a page in Safari.

## Use an external install

Follow the steps above, and navigate to [ios-safari-debug.besties.house](https://ios-safari-debug.besties.house/).

## Selfhosting

```sh
git clone https://git.gay/besties/ios-safari-remote-debug/
cd ios-safari-remote-debug
go build
./ios-safari-remote-debug build
./ios-safari-remote-debug serve
```

Then, once again run `ios_webkit_debug_proxy`. Then you can navigate to http://127.0.0.1:8924!
