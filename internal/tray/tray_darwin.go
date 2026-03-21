package tray

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa

#import <Cocoa/Cocoa.h>

static NSStatusItem *statusItem = nil;
static NSMenu *statusMenu = nil;

void createStatusItem() {
    dispatch_async(dispatch_get_main_queue(), ^{
        statusItem = [[NSStatusBar systemStatusBar] statusItemWithLength:NSVariableStatusItemLength];
        statusItem.button.title = @"WG";
        statusItem.button.toolTip = @"WG YubiKey Manager";

        statusMenu = [[NSMenu alloc] init];
        [statusMenu addItemWithTitle:@"Disconnected" action:nil keyEquivalent:@""];
        [statusMenu addItem:[NSMenuItem separatorItem]];

        NSMenuItem *showItem = [statusMenu addItemWithTitle:@"Show Window" action:@selector(unhide:) keyEquivalent:@""];
        showItem.target = [NSApplication sharedApplication];

        NSMenuItem *quitItem = [statusMenu addItemWithTitle:@"Quit" action:@selector(terminate:) keyEquivalent:@"q"];
        quitItem.target = [NSApplication sharedApplication];

        statusItem.menu = statusMenu;
    });
}

void updateStatusItemTitle(const char *title) {
    NSString *t = [NSString stringWithUTF8String:title];
    dispatch_async(dispatch_get_main_queue(), ^{
        if (statusItem) {
            statusItem.button.title = t;
        }
    });
}

void updateStatusMenuFirstItem(const char *text) {
    NSString *t = [NSString stringWithUTF8String:text];
    dispatch_async(dispatch_get_main_queue(), ^{
        if (statusMenu && statusMenu.itemArray.count > 0) {
            statusMenu.itemArray[0].title = t;
        }
    });
}
*/
import "C"

// Init creates the macOS menu bar status item.
// Must be called after NSApplication is running (e.g. from Wails OnStartup).
func Init() {
	C.createStatusItem()
	// Set initial state
	C.updateStatusItemTitle(C.CString("VPN ○"))
}

// UpdateStatus updates the menu bar icon text and status.
func UpdateStatus(connected bool, tunnelName string) {
	if connected {
		C.updateStatusItemTitle(C.CString("VPN ●"))
		C.updateStatusMenuFirstItem(C.CString("Connected: " + tunnelName))
	} else {
		C.updateStatusItemTitle(C.CString("VPN ○"))
		C.updateStatusMenuFirstItem(C.CString("Disconnected"))
	}
}
