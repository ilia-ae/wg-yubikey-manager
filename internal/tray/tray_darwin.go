package tray

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa -framework Carbon

#import <Cocoa/Cocoa.h>
#import <Carbon/Carbon.h>

// Hide dock icon using Carbon TransformProcessType
void hideDockIcon() {
    ProcessSerialNumber psn = {0, kCurrentProcess};
    TransformProcessType(&psn, kProcessTransformToUIElementApplication);
}

// Show dock icon (for Settings window)
void showDockIcon() {
    ProcessSerialNumber psn = {0, kCurrentProcess};
    TransformProcessType(&psn, kProcessTransformToForegroundApplication);
}

// Forward declarations of Go callbacks (defined in callbacks_darwin.go)
extern void goTrayConnect(char *name);
extern void goTrayDisconnect(void);
extern void goTrayShowSettings(void);

static NSStatusItem *statusItem = nil;
static NSMenu *statusMenu = nil;

// ── Menu handler ──────────────────────────────────────────────

@interface WGMenuHandler : NSObject
- (void)connectTunnel:(NSMenuItem *)sender;
- (void)disconnectTunnel:(id)sender;
- (void)showSettings:(id)sender;
- (void)quitApp:(id)sender;
@end

@implementation WGMenuHandler

- (void)connectTunnel:(NSMenuItem *)sender {
    NSString *name = [sender.representedObject copy];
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
    dispatch_async(dispatch_get_global_queue(DISPATCH_QUEUE_PRIORITY_DEFAULT, 0), ^{
        goTrayShowSettings();
    });
}

- (void)quitApp:(id)sender {
    [[NSApplication sharedApplication] terminate:nil];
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
        statusItem.button.title = @"\u25A1";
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

        NSLog(@"WG YubiKey Manager: tray ready");
    });
}

// ── Rebuild menu dynamically ─────────────────────────────────

void rebuildMenuFromJSON(const char *tunnelsJSON, const char *activeName) {
    NSString *json = [[NSString stringWithUTF8String:tunnelsJSON] copy];
    NSString *active = activeName ? [[NSString stringWithUTF8String:activeName] copy] : @"";

    dispatch_async(dispatch_get_main_queue(), ^{
        if (!statusMenu || !menuHandler) return;

        [statusMenu removeAllItems];

        // Status header
        // Parse tunnels
        NSData *data = [json dataUsingEncoding:NSUTF8StringEncoding];
        NSArray *tunnels = [NSJSONSerialization JSONObjectWithData:data options:0 error:nil];

        if (active.length > 0) {
            statusItem.button.title = @"\u25A0";
        } else {
            statusItem.button.title = @"\u25A1";
        }

        if (tunnels && tunnels.count > 0) {
            for (NSDictionary *t in tunnels) {
                NSString *name = t[@"name"];
                BOOL connected = [t[@"connected"] boolValue];
                NSString *iface = t[@"iface"];

                if (connected) {
                    NSString *title = [NSString stringWithFormat:@"\u25A0 %@  \u2014  Disconnect", name];
                    NSMenuItem *item = [[NSMenuItem alloc] initWithTitle:title
                        action:@selector(disconnectTunnel:) keyEquivalent:@""];
                    item.target = menuHandler;
                    [statusMenu addItem:item];

                    // Detail rows in menu (disabled, informational)
                    NSString *endpoint = t[@"endpoint"] ?: @"";
                    NSString *localIP = t[@"local_ip"] ?: @"";
                    NSString *uptime = t[@"uptime"] ?: @"";
                    NSString *ping = t[@"ping"] ?: @"";
                    NSDictionary *smallAttrs = @{
                        NSFontAttributeName: [NSFont systemFontOfSize:11],
                        NSForegroundColorAttributeName: [NSColor secondaryLabelColor]
                    };

                    if (localIP.length > 0 || iface.length > 0) {
                        NSString *line1 = [NSString stringWithFormat:@"    %@ \u2022 %@", localIP ?: @"", iface ?: @""];
                        NSMenuItem *d1 = [[NSMenuItem alloc] initWithTitle:@"" action:nil keyEquivalent:@""];
                        d1.attributedTitle = [[NSAttributedString alloc] initWithString:line1 attributes:smallAttrs];
                        [statusMenu addItem:d1];
                    }
                    if (endpoint.length > 0) {
                        NSString *line2 = [NSString stringWithFormat:@"    %@", endpoint];
                        NSMenuItem *d2 = [[NSMenuItem alloc] initWithTitle:@"" action:nil keyEquivalent:@""];
                        d2.attributedTitle = [[NSAttributedString alloc] initWithString:line2 attributes:smallAttrs];
                        [statusMenu addItem:d2];
                    }
                    NSString *handshake = t[@"handshake"] ?: @"";
                    NSString *transfer = t[@"transfer"] ?: @"";

                    if (ping.length > 0 || uptime.length > 0) {
                        NSMutableString *line3 = [NSMutableString stringWithString:@"    "];
                        if (ping.length > 0) [line3 appendFormat:@"Ping: %@", ping];
                        if (ping.length > 0 && uptime.length > 0) [line3 appendString:@" \u2022 "];
                        if (uptime.length > 0) [line3 appendFormat:@"Uptime: %@", uptime];
                        NSMenuItem *d3 = [[NSMenuItem alloc] initWithTitle:@"" action:nil keyEquivalent:@""];
                        d3.attributedTitle = [[NSAttributedString alloc] initWithString:line3 attributes:smallAttrs];
                        [statusMenu addItem:d3];
                    }
                    if (handshake.length > 0 || transfer.length > 0) {
                        NSMutableString *line4 = [NSMutableString stringWithString:@"    "];
                        if (handshake.length > 0) [line4 appendFormat:@"Handshake: %@", handshake];
                        if (handshake.length > 0 && transfer.length > 0) [line4 appendString:@" \u2022 "];
                        if (transfer.length > 0) [line4 appendFormat:@"%@", transfer];
                        NSMenuItem *d4 = [[NSMenuItem alloc] initWithTitle:@"" action:nil keyEquivalent:@""];
                        d4.attributedTitle = [[NSAttributedString alloc] initWithString:line4 attributes:smallAttrs];
                        [statusMenu addItem:d4];
                    }

                    // Tooltip too
                    statusItem.button.toolTip = [NSString stringWithFormat:@"%@ on %@\n%@", name, iface ?: @"", endpoint];
                } else {
                    NSString *title = [NSString stringWithFormat:@"\u25A1 %@  \u2014  Connect", name];
                    NSMenuItem *item = [[NSMenuItem alloc] initWithTitle:title
                        action:@selector(connectTunnel:) keyEquivalent:@""];
                    item.target = menuHandler;
                    item.representedObject = name;
                    [statusMenu addItem:item];
                }
            }
        } else {
            [statusMenu addItemWithTitle:@"No tunnels" action:nil keyEquivalent:@""];
        }

        if (active.length == 0) {
            statusItem.button.toolTip = @"WG YubiKey Manager — Disconnected";
        }

        [statusMenu addItem:[NSMenuItem separatorItem]];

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

*/
import "C"

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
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
	Endpoint  string `json:"endpoint"`
	LocalIP   string `json:"local_ip"`
	Uptime    string `json:"uptime"`
	Ping      string `json:"ping"`
	Handshake string `json:"handshake"`
	Transfer  string `json:"transfer"`
	CreatedAt string `json:"created_at"`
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
// Memory is freed inside C after dispatch_after copies the strings.
func UpdateMenu(tunnels []TunnelMenuItem, activeName string) {
	data, _ := json.Marshal(tunnels)
	// C.rebuildMenuFromJSON copies strings into NSString immediately,
	// so we can free after the call returns
	cJSON := C.CString(string(data))
	var cActive *C.char
	if activeName != "" {
		cActive = C.CString(activeName)
	}
	C.rebuildMenuFromJSON(cJSON, cActive)
	// Free AFTER the C function returns (it already copied to NSString)
	C.free(unsafe.Pointer(cJSON))
	if cActive != nil {
		C.free(unsafe.Pointer(cActive))
	}
}

var showWindowFn func()

// SetShowWindow sets the function to show the settings window.
func SetShowWindow(fn func()) {
	showWindowFn = fn
}

// ShowWindow brings the settings window to front and shows dock icon.
func ShowWindow() {
	C.showDockIcon()
	if showWindowFn != nil {
		showWindowFn()
	}
}

// HideDockIcon hides the app from Dock (call when window closes).
func HideDockIcon() {
	C.hideDockIcon()
}

// AskPin shows a native macOS PIN dialog via osascript subprocess.
func AskPin(tunnelName string) string {
	script := fmt.Sprintf(
		`tell application "System Events" to return text returned of (display dialog "Enter YubiKey PIN to connect to %s:" default answer "" with hidden answer with title "WG YubiKey Manager")`,
		tunnelName,
	)
	cmd := exec.Command("osascript", "-e", script)
	out, err := cmd.Output()
	if err != nil {
		return "" // user cancelled or error
	}
	return strings.TrimSpace(string(out))
}
