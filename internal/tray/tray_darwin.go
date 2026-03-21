package tray

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa

#import <Cocoa/Cocoa.h>

// Forward declarations of Go callbacks (defined in callbacks_darwin.go)
extern void goTrayConnect(char *name);
extern void goTrayDisconnect(void);
extern void goTrayShowSettings(void);

static NSStatusItem *statusItem = nil;
static NSMenu *statusMenu = nil;

// ── Menu handler ──────────────────────────────────────────────

@interface WGMenuHandler : NSObject <NSWindowDelegate>
- (void)connectTunnel:(NSMenuItem *)sender;
- (void)disconnectTunnel:(id)sender;
- (void)showSettings:(id)sender;
- (void)quitApp:(id)sender;
@end

@implementation WGMenuHandler

- (void)connectTunnel:(NSMenuItem *)sender {
    NSString *name = sender.representedObject;
    if (!name) return;
    dispatch_async(dispatch_get_global_queue(DISPATCH_QUEUE_PRIORITY_DEFAULT, 0), ^{
        goTrayConnect((char *)[name UTF8String]);
    });
}

- (void)disconnectTunnel:(id)sender {
    dispatch_async(dispatch_get_global_queue(DISPATCH_QUEUE_PRIORITY_DEFAULT, 0), ^{
        goTrayDisconnect();
    });
}

- (void)showSettings:(id)sender {
    NSArray *windows = [[NSApplication sharedApplication] windows];
    for (NSWindow *w in windows) {
        if (w.canBecomeMainWindow) {
            [w makeKeyAndOrderFront:nil];
            break;
        }
    }
    [[NSApplication sharedApplication] activateIgnoringOtherApps:YES];
}

- (void)quitApp:(id)sender {
    [[NSApplication sharedApplication] terminate:nil];
}

- (BOOL)windowShouldClose:(NSWindow *)sender {
    [sender orderOut:nil];
    return NO;
}
@end

static WGMenuHandler *menuHandler = nil;

// ── Create status item ──────────────────────────────────────

void createStatusItem() {
    dispatch_after(dispatch_time(DISPATCH_TIME_NOW, 2 * NSEC_PER_SEC), dispatch_get_main_queue(), ^{
        menuHandler = [[WGMenuHandler alloc] init];
        [menuHandler retain];

        statusItem = [[NSStatusBar systemStatusBar] statusItemWithLength:NSVariableStatusItemLength];
        [statusItem retain];
        statusItem.button.title = @"\u25CB";
        statusItem.button.toolTip = @"WG YubiKey Manager";

        statusMenu = [[NSMenu alloc] init];
        [statusMenu retain];
        [statusMenu addItemWithTitle:@"Disconnected" action:nil keyEquivalent:@""];
        [statusMenu addItem:[NSMenuItem separatorItem]];
        NSMenuItem *s = [statusMenu addItemWithTitle:@"Settings..." action:@selector(showSettings:) keyEquivalent:@","];
        s.target = menuHandler;
        NSMenuItem *q = [statusMenu addItemWithTitle:@"Quit" action:@selector(quitApp:) keyEquivalent:@"q"];
        q.target = menuHandler;

        statusItem.menu = statusMenu;

        // Intercept window close
        NSArray *windows = [[NSApplication sharedApplication] windows];
        for (NSWindow *w in windows) {
            if (w.canBecomeMainWindow) {
                w.delegate = menuHandler;
                break;
            }
        }

        NSLog(@"WG YubiKey Manager: tray ready");
    });
}

// ── Rebuild menu dynamically ─────────────────────────────────

void rebuildMenuFromJSON(const char *tunnelsJSON, const char *activeName) {
    NSString *json = [NSString stringWithUTF8String:tunnelsJSON];
    NSString *active = activeName ? [NSString stringWithUTF8String:activeName] : @"";

    dispatch_async(dispatch_get_main_queue(), ^{
        if (!statusMenu || !menuHandler) return;

        [statusMenu removeAllItems];

        // Status header
        if (active.length > 0) {
            statusItem.button.title = @"\u25CF";
            [statusMenu addItemWithTitle:[NSString stringWithFormat:@"\u25CF %@", active] action:nil keyEquivalent:@""];
        } else {
            statusItem.button.title = @"\u25CB";
            [statusMenu addItemWithTitle:@"Disconnected" action:nil keyEquivalent:@""];
        }

        [statusMenu addItem:[NSMenuItem separatorItem]];

        // Parse tunnels
        NSData *data = [json dataUsingEncoding:NSUTF8StringEncoding];
        NSArray *tunnels = [NSJSONSerialization JSONObjectWithData:data options:0 error:nil];

        if (tunnels && tunnels.count > 0) {
            for (NSDictionary *t in tunnels) {
                NSString *name = t[@"name"];
                BOOL connected = [t[@"connected"] boolValue];
                NSString *iface = t[@"iface"];

                if (connected) {
                    NSString *title = [NSString stringWithFormat:@"\u25CF %@ (%@)", name, iface ?: @""];
                    NSMenuItem *item = [[NSMenuItem alloc] initWithTitle:title
                        action:@selector(disconnectTunnel:) keyEquivalent:@""];
                    item.target = menuHandler;
                    [statusMenu addItem:item];
                } else {
                    NSMenuItem *item = [[NSMenuItem alloc] initWithTitle:name
                        action:@selector(connectTunnel:) keyEquivalent:@""];
                    item.target = menuHandler;
                    item.representedObject = name;
                    [statusMenu addItem:item];
                }
            }
            [statusMenu addItem:[NSMenuItem separatorItem]];
        }

        NSMenuItem *s = [[NSMenuItem alloc] initWithTitle:@"Settings..."
            action:@selector(showSettings:) keyEquivalent:@","];
        s.target = menuHandler;
        [statusMenu addItem:s];

        NSMenuItem *q = [[NSMenuItem alloc] initWithTitle:@"Quit"
            action:@selector(quitApp:) keyEquivalent:@"q"];
        q.target = menuHandler;
        [statusMenu addItem:q];
    });
}

void showMainWindow() {
    dispatch_async(dispatch_get_main_queue(), ^{
        if (menuHandler) { [menuHandler showSettings:nil]; }
    });
}

// ── AppleScript PIN dialog ───────────────────────────────────

char* askPinDialog(const char *tunnelName) {
    NSString *name = [NSString stringWithUTF8String:tunnelName];
    NSString *script = [NSString stringWithFormat:
        @"tell application \"System Events\"\n"
        @"  display dialog \"Enter YubiKey PIN to connect to %@:\" "
        @"default answer \"\" with hidden answer "
        @"with title \"WG YubiKey Manager\"\n"
        @"  return text returned of result\n"
        @"end tell", name];

    __block char *result = NULL;

    dispatch_sync(dispatch_get_main_queue(), ^{
        NSAppleScript *as = [[NSAppleScript alloc] initWithSource:script];
        NSDictionary *err = nil;
        NSAppleEventDescriptor *out = [as executeAndReturnError:&err];
        if (out && !err) {
            NSString *pin = [out stringValue];
            if (pin && pin.length > 0) {
                result = strdup([pin UTF8String]);
            }
        }
    });

    return result;
}
*/
import "C"

import (
	"encoding/json"
	"unsafe"
)

// ConnectFunc is called when user clicks Connect in tray menu.
type ConnectFunc func(name, pin string) error

// DisconnectFunc is called when user clicks Disconnect.
type DisconnectFunc func() error

// TunnelMenuItem represents a tunnel in the tray menu.
type TunnelMenuItem struct {
	Name      string `json:"name"`
	Connected bool   `json:"connected"`
	Iface     string `json:"iface"`
}

var (
	connectFn    ConnectFunc
	disconnectFn DisconnectFunc
)

// SetCallbacks sets the Go functions that tray menu actions will invoke.
func SetCallbacks(onConnect ConnectFunc, onDisconnect DisconnectFunc) {
	connectFn = onConnect
	disconnectFn = onDisconnect
}

// Init creates the macOS menu bar status item.
func Init() {
	C.createStatusItem()
}

// UpdateMenu rebuilds the tray menu with current tunnel state.
func UpdateMenu(tunnels []TunnelMenuItem, activeName string) {
	data, _ := json.Marshal(tunnels)
	cJSON := C.CString(string(data))
	defer C.free(unsafe.Pointer(cJSON))

	var cActive *C.char
	if activeName != "" {
		cActive = C.CString(activeName)
		defer C.free(unsafe.Pointer(cActive))
	}
	C.rebuildMenuFromJSON(cJSON, cActive)
}

// ShowWindow brings the settings window to front.
func ShowWindow() {
	C.showMainWindow()
}

// AskPin shows a native macOS PIN dialog and returns the entered PIN.
func AskPin(tunnelName string) string {
	cName := C.CString(tunnelName)
	defer C.free(unsafe.Pointer(cName))

	cPin := C.askPinDialog(cName)
	if cPin == nil {
		return ""
	}
	pin := C.GoString(cPin)
	C.free(unsafe.Pointer(cPin))
	return pin
}
