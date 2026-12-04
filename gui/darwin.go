//go:build darwin && cgo

package gui

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework CoreGraphics -framework Cocoa -framework QuartzCore
#import <Cocoa/Cocoa.h>
#import <QuartzCore/QuartzCore.h>
#include <stdlib.h>

static NSPanel *panel;
static BOOL shown, debugOverlay;
enum { TopLeft, TopCenter, TopRight };
static int position;
static NSUInteger displayIndex;
static unsigned refreshID;
static NSTextField *names[3], *counts[3];
static const CGFloat side = 112, gap = 6, margin = 16, topMargin = 8;

static NSTextField *label(NSView *view, NSRect frame, NSFont *font, NSColor *color) {
    NSTextField *field = [NSTextField wrappingLabelWithString:@""];
    field.font = font;
    field.textColor = color;
    field.alignment = NSTextAlignmentCenter;
    field.frame = frame;
    [view addSubview:field];
    return field;
}

static void place(void) {
    NSArray<NSScreen *> *screens = NSScreen.screens;
    NSScreen *screen = displayIndex < screens.count ? screens[displayIndex] : screens.firstObject;
    if (!screen) return;
    NSRect area = screen.visibleFrame;
    CGFloat width = NSWidth(panel.frame);
    CGFloat x = NSMaxX(area) - margin - width;
    if (position == TopLeft) x = NSMinX(area) + margin;
    if (position == TopCenter) x = NSMidX(area) - width / 2;
    [panel setFrameTopLeftPoint:NSMakePoint(x, NSMaxY(area)-topMargin)];
}

static void diagnose(void) {
    NSArray *screens = NSScreen.screens;
    NSLog(@"[overlay] level=%ld space=%d visible=%d display=%ld/%ld frame=%@",
        (long)panel.level, panel.onActiveSpace,
        !!(panel.occlusionState & NSWindowOcclusionStateVisible),
        panel.screen ? (long)[screens indexOfObject:panel.screen]+1 : 0L,
        (long)screens.count, NSStringFromRect(panel.frame));
    pid_t pid = NSWorkspace.sharedWorkspace.frontmostApplication.processIdentifier;
    NSArray *list = CFBridgingRelease(CGWindowListCopyWindowInfo(
        kCGWindowListOptionOnScreenOnly | kCGWindowListExcludeDesktopElements, kCGNullWindowID));
    for (NSDictionary *w in list) {
        if ([w[(__bridge NSString *)kCGWindowOwnerPID] intValue] != pid) continue;
        CGRect r;
        if (!CGRectMakeWithDictionaryRepresentation((__bridge CFDictionaryRef)w[(__bridge NSString *)kCGWindowBounds], &r)
            || r.size.width < 400 || r.size.height < 300) continue;
        r.origin.y = NSMaxY(NSScreen.screens.firstObject.frame) - CGRectGetMaxY(r);
        NSLog(@"[front] level=%@ frame=%@ overlaps=%d", w[(__bridge NSString *)kCGWindowLayer],
              NSStringFromRect(r), NSIntersectsRect(r,panel.frame));
    }
}

static void refresh(void) {
    if (!shown) return;
    place();
    [panel orderFrontRegardless];
    unsigned token = ++refreshID;
    dispatch_after(dispatch_time(DISPATCH_TIME_NOW, 700*NSEC_PER_MSEC), dispatch_get_main_queue(), ^{
        if (!shown || token != refreshID) return;
        place();
        [panel orderFrontRegardless];
        if (debugOverlay) diagnose();
    });
}

static void launch(int corner, int display, int debug) {
  @autoreleasepool {
    [NSApplication sharedApplication];
    position = corner;
    displayIndex = display-1;
    debugOverlay = debug;
    if (displayIndex >= NSScreen.screens.count)
        NSLog(@"Display %d is unavailable. Using the primary display.",display);
    [NSApp setActivationPolicy:NSApplicationActivationPolicyAccessory];
    NSRect frame = NSMakeRect(0,0,3*side+4*gap,side+2*gap);
    panel = [[NSPanel alloc] initWithContentRect:frame
        styleMask:NSWindowStyleMaskBorderless | NSWindowStyleMaskNonactivatingPanel
        backing:NSBackingStoreBuffered defer:NO];
    panel.ignoresMouseEvents = YES;
    panel.hidesOnDeactivate = NO;
    panel.opaque = NO;
    panel.backgroundColor = NSColor.clearColor;
    panel.level = NSPopUpMenuWindowLevel + 1;
    panel.collectionBehavior = NSWindowCollectionBehaviorCanJoinAllSpaces |
        NSWindowCollectionBehaviorStationary | NSWindowCollectionBehaviorFullScreenAuxiliary | NSWindowCollectionBehaviorIgnoresCycle;
    if (@available(macOS 13.0, *)) {
        panel.collectionBehavior |= NSWindowCollectionBehaviorCanJoinAllApplications;
    }
    NSView *root = panel.contentView;
    root.wantsLayer = YES;
    root.layer.cornerRadius = 14;
    root.layer.backgroundColor = [NSColor colorWithWhite:0.04 alpha:0.84].CGColor;
    NSColor *accent = [NSColor colorWithSRGBRed:0.48 green:0.94 blue:0.89 alpha:1];
    for (int i=0;i<3;i++) {
        NSView *tile = [[NSView alloc] initWithFrame:NSMakeRect(gap+i*(side+gap),gap,side,side)];
        tile.wantsLayer = YES;
        tile.layer.cornerRadius = 9;
        tile.layer.backgroundColor = [NSColor colorWithSRGBRed:0.09 green:0.16 blue:0.19 alpha:0.9].CGColor;
        tile.layer.borderWidth = 1;
        tile.layer.borderColor = [accent colorWithAlphaComponent:0.28].CGColor;
        [root addSubview:tile];
        names[i] = label(tile,NSMakeRect(5,57,side-10,45),
            [NSFont systemFontOfSize:13 weight:NSFontWeightSemibold],NSColor.whiteColor);
        counts[i] = label(tile,NSMakeRect(3,6,side-6,52),
            [NSFont monospacedDigitSystemFontOfSize:40 weight:NSFontWeightBold],accent);
    }
    place();
    id observer = [NSNotificationCenter.defaultCenter addObserverForName:NSApplicationDidChangeScreenParametersNotification
        object:nil queue:NSOperationQueue.mainQueue usingBlock:^(NSNotification *note){ refresh(); }];
    NSNotificationCenter *workspace = NSWorkspace.sharedWorkspace.notificationCenter;
    id spaces = [workspace addObserverForName:NSWorkspaceActiveSpaceDidChangeNotification
        object:nil queue:NSOperationQueue.mainQueue usingBlock:^(NSNotification *note){ refresh(); }];
    id apps = [workspace addObserverForName:NSWorkspaceDidActivateApplicationNotification
        object:nil queue:NSOperationQueue.mainQueue usingBlock:^(NSNotification *note){ refresh(); }];
    [NSApp run];
    shown = NO;
    [workspace removeObserver:apps];
    [workspace removeObserver:spaces];
    [NSNotificationCenter.defaultCenter removeObserver:observer];
    [panel orderOut:nil];
  }
}

static void update(const char *a,int x,const char *b,int y,const char *c,int z) {
  @autoreleasepool {
    NSArray *titles = @[@(a),@(b),@(c)];
    NSArray *values = @[@(x),@(y),@(z)];
    dispatch_async(dispatch_get_main_queue(), ^{
        shown = [titles[0] length] != 0;
        if (!shown) { [panel orderOut:nil]; return; }
        for (int i=0;i<3;i++) {
            names[i].stringValue = titles[i];
            counts[i].stringValue = [values[i] intValue] ? [values[i] stringValue] : @"?";
        }
        refresh();
    });
  }
}

static void finish(void) {
    dispatch_async(dispatch_get_main_queue(), ^{
        [NSApp stop:nil];
        [NSApp postEvent:[NSEvent otherEventWithType:NSEventTypeApplicationDefined
            location:NSZeroPoint modifierFlags:0 timestamp:0 windowNumber:0
            context:nil subtype:0 data1:0 data2:0] atStart:YES];
    });
}
*/
import "C"

import (
	"runtime"
	"unsafe"
)

func init() { runtime.LockOSThread() }

func Run(position Corner, display int, debug bool, watch func(func(Layout))) {
	corner := C.int(C.TopRight)
	switch position {
	case TopLeft:
		corner = C.TopLeft
	case TopCenter:
		corner = C.TopCenter
	}
	go func() {
		watch(func(cards Layout) {
			var names [3]*C.char
			for i, c := range cards {
				names[i] = C.CString(c.Name)
				defer C.free(unsafe.Pointer(names[i]))
			}
			C.update(names[0], C.int(cards[0].Count), names[1], C.int(cards[1].Count), names[2], C.int(cards[2].Count))
		})
		C.finish()
	}()
	var diagnostics C.int
	if debug {
		diagnostics = 1
	}
	C.launch(corner, C.int(display), diagnostics)
}
