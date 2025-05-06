# ios-safari-remote-debug

A remote debugger for iOS Safari- that you can run on a remote server!

<video width="432" height="243" src="https://git.gay/besties/ios-safari-remote-debug/raw/branch/main/demo/demo.mp4" type="video/mp4" controls></video>

You will need to run an install of [ios_webkit_debug_proxy](https://github.com/google/ios-webkit-debug-proxy/) on the device you'll be accessing the debugger from. You'll need to be connected over a cable to an iPhone, and be navigated to a page in Safari.

## Use an external install

Follow the steps above, and navigate to [ios-safari-debug.besties.house](https://ios-safari-debug.besties.house/). You may need a CORS unblocking extension such as [this one](https://chromewebstore.google.com/detail/allow-cors-access-control/lhobafahddgcelffkeicbaginigeejlf)-- you should not allow this on sites you do not trust!

If you get the error "Unsupported IOS version" you'll need to self-host with a Webkit version that matches your device.

## Selfhosting

```sh
git clone https://git.gay/besties/ios-safari-remote-debug/
cd ios-safari-remote-debug
go build
# Use a current release tag (Otherwise you'll likely have JS bundled in that's too new for your browser)
./ios-safari-remote-debug build -t releases/Apple/Safari-17.5-macOS-14.5
./ios-safari-remote-debug serve
```

The tag is a tag in the https://github.com/WebKit/WebKit repository. Since github doesn't allow searching tags, you'll need to clone the repository manually to look up the tag.

Then, once again run `ios_webkit_debug_proxy`. Then you can navigate to http://127.0.0.1:8924!

## License

WebKit is the copyrighted work of Apple. ios-safari-remote-debug is (c) [besties](https://besties.house) ([hazycora](https://hazy.sh)) and under the AGPL.
