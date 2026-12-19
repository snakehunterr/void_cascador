//go:build darwin && cgo

package gui

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework CoreGraphics -framework Cocoa -framework QuartzCore
#import <Cocoa/Cocoa.h>
#import <QuartzCore/QuartzCore.h>
#include <stdlib.h>

extern void createRoutePanel(NSPanel *cards, NSUInteger display, BOOL debug);
extern void setRoute(const void *pixels, int width, int height);
extern void refreshRoute(void);
extern void createStatusMenu(void);
extern void setTrayState(int active, const char *tip, const char *remaining);
extern void setAppIcon(const void *bytes, unsigned long length);
extern void removeStatusMenu(void);

extern void overlayLog(int warn, char *message);

static void logPanel(int warn, NSString *format, ...) {
    va_list args;
    va_start(args, format);
    NSString *message = [[NSString alloc] initWithFormat:format arguments:args];
    va_end(args);
    overlayLog(warn, (char *)message.UTF8String);
}

static NSPanel *panel;
static NSView *body;
static CALayer *rim;
static CAGradientLayer *sweep;
static unsigned transitionID;
static const double enterTime = 0.42, exitTime = 0.34, turnTime = 3.6, holdTime = 1.0;
static BOOL shown, departing, quitting, debugOverlay;
static NSColor *accent, *yellow;
enum { TopLeft, TopCenter, TopRight };
static int position;
static NSUInteger displayIndex;
static unsigned refreshID;
static NSTextField *names[3], *counts[3];
static const CGFloat side = 112, gap = 6, margin = 16, topMargin = 4;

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
    CGFloat top = NSMaxY(screen.frame);
    if (@available(macOS 12.0, *)) {
        if (screen.safeAreaInsets.top > 0 &&
            x + width > NSMaxX(screen.auxiliaryTopLeftArea) &&
            x < NSMinX(screen.auxiliaryTopRightArea)) {
            top -= screen.safeAreaInsets.top;
        }
    }
    CGFloat bottom = top - topMargin - NSHeight(body.bounds);
    NSRect target = NSMakeRect(x, bottom, width, NSMaxY(screen.frame)-bottom);
    if (!NSEqualRects(target, panel.frame)) [panel setFrame:target display:YES];
}

static void diagnose(void) {
    NSRect content = [panel convertRectToScreen:[body convertRect:body.bounds toView:nil]];
    logPanel(0, @"[overlay] topMargin=%g actualTopGap=%g pt", topMargin,
          NSMaxY(panel.screen.frame) - NSMaxY(content));
    NSArray *screens = NSScreen.screens;
    logPanel(0, @"[overlay] level=%ld space=%d visible=%d display=%ld/%ld frame=%@",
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
        logPanel(0, @"[front] level=%@ frame=%@ overlaps=%d", w[(__bridge NSString *)kCGWindowLayer],
              NSStringFromRect(r), NSIntersectsRect(r,panel.frame));
    }
}

static void refresh(void) {
    refreshRoute();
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

static void makeRim(void) {
    CGRect rect = body.bounds;
    rim = [CALayer layer];
    rim.frame = rect;
    rim.hidden = YES;
    CAShapeLayer *mask = [CAShapeLayer layer];
    mask.frame = rect;
    CGPathRef path = CGPathCreateWithRoundedRect(CGRectInset(rect,1.5,1.5),12.5,12.5,NULL);
    mask.path = path;
    CGPathRelease(path);
    mask.fillColor = nil;
    mask.strokeColor = NSColor.whiteColor.CGColor;
    mask.lineWidth = 3;
    rim.mask = mask;
    CGFloat size = ceil(hypot(rect.size.width, rect.size.height))+2;
    sweep = [CAGradientLayer layer];
    sweep.bounds = CGRectMake(0,0,size,size);
    sweep.position = CGPointMake(CGRectGetMidX(rect),CGRectGetMidY(rect));
    sweep.startPoint = CGPointMake(0,0.5);
    sweep.endPoint = CGPointMake(1,0.5);
    yellow = [NSColor colorWithSRGBRed:1 green:0.84 blue:0.22 alpha:1];
    sweep.colors = @[(__bridge id)[yellow colorWithAlphaComponent:0].CGColor, (__bridge id)yellow.CGColor];
    sweep.locations = @[@0.42,@0.58];
    [rim addSublayer:sweep];
    [body.layer addSublayer:rim];
}

static void tint(NSColor *color) {
    for (int i=0;i<3;i++) {
        counts[i].textColor = color;
        counts[i].superview.layer.borderColor = [color colorWithAlphaComponent:0.28].CGColor;
    }
}

static void resetRim(void) {
    [CATransaction begin];
    [CATransaction setDisableActions:YES];
    rim.hidden = YES;
    rim.backgroundColor = nil;
    sweep.hidden = NO;
    [body.layer removeAnimationForKey:@"pulse"];
    tint(accent);
    [rim removeAllAnimations];
    [sweep removeAllAnimations];
    [CATransaction commit];
}

static void highlight(void) {
    dispatch_async(dispatch_get_main_queue(), ^{
        if (!shown || !rim.hidden) return;
        [CATransaction begin];
        [CATransaction setDisableActions:YES];
        rim.hidden = NO;
        CABasicAnimation *fade = [CABasicAnimation animationWithKeyPath:@"opacity"];
        fade.fromValue = @0;
        fade.toValue = @1;
        fade.duration = 0.25;
        [rim addAnimation:fade forKey:@"fade"];
        CABasicAnimation *turn = [CABasicAnimation animationWithKeyPath:@"transform.rotation.z"];
        turn.fromValue = @0;
        turn.toValue = @(-2*M_PI);
        turn.duration = turnTime;
        turn.repeatCount = HUGE_VALF;
        turn.timingFunction = [CAMediaTimingFunction functionWithName:kCAMediaTimingFunctionLinear];
        [sweep addAnimation:turn forKey:@"turn"];
        [CATransaction commit];
    });
}

static void stopApp(void) {
        [NSApp stop:nil];
        [NSApp postEvent:[NSEvent otherEventWithType:NSEventTypeApplicationDefined
            location:NSZeroPoint modifierFlags:0 timestamp:0 windowNumber:0
            context:nil subtype:0 data1:0 data2:0] atStart:YES];
}

static void slide(BOOL entering) {
    if (shown == entering) return;
    shown = entering;
    unsigned token = ++transitionID;
    if (entering) { place(); resetRim(); }
    CALayer *layer = body.layer;
    CGFloat distance = NSHeight(panel.frame);
    CGFloat from = entering ? distance : 0;
    if ([layer animationForKey:@"slide"] && layer.presentationLayer)
        from = layer.presentationLayer.transform.m42;
    CABasicAnimation *move = [CABasicAnimation animationWithKeyPath:@"transform.translation.y"];
    move.fromValue = @(from);
    move.toValue = entering ? @0 : @(distance);
    move.duration = entering ? enterTime : exitTime;
    move.timingFunction = [CAMediaTimingFunction functionWithControlPoints:0.42 :0 :0.24 :1];
    [CATransaction begin];
    [CATransaction setDisableActions:YES];
    if (!entering) {
        move.fillMode = kCAFillModeForwards;
        move.removedOnCompletion = NO;
        [CATransaction setCompletionBlock:^{
            if (token != transitionID || shown) return;
            [panel orderOut:nil];
            resetRim();
            [layer removeAnimationForKey:@"slide"];
            departing = NO;
            if (quitting) stopApp();
        }];
    }
    [layer addAnimation:move forKey:@"slide"];
    if (entering) refresh();
    [CATransaction commit];
}

static void depart(void) {
    if (!shown || departing) return;
    departing = YES;
    unsigned token = ++transitionID;
    [CATransaction begin];
    [CATransaction setDisableActions:YES];
    [rim removeAllAnimations];
    [sweep removeAllAnimations];
    sweep.hidden = YES;
    rim.hidden = NO;
    rim.backgroundColor = yellow.CGColor;
    tint(yellow);
    CAKeyframeAnimation *pulse = [CAKeyframeAnimation animationWithKeyPath:@"opacity"];
    pulse.values = @[@1,@0.78,@1,@0.78,@1];
    CAMediaTimingFunction *ease = [CAMediaTimingFunction functionWithName:kCAMediaTimingFunctionEaseInEaseOut];
    pulse.timingFunctions = @[ease,ease,ease,ease];
    pulse.duration = holdTime;
    [body.layer addAnimation:pulse forKey:@"pulse"];
    [CATransaction commit];
    dispatch_after(dispatch_time(DISPATCH_TIME_NOW,holdTime*NSEC_PER_SEC),dispatch_get_main_queue(), ^{
        if (!departing || token != transitionID) return;
        [body.layer removeAnimationForKey:@"pulse"];
        slide(NO);
    });
}

static void launch(int corner, int display, int debug) {
  @autoreleasepool {
    [NSApplication sharedApplication];
    position = corner;
    displayIndex = display-1;
    debugOverlay = debug;
    if (displayIndex >= NSScreen.screens.count)
        logPanel(1, @"Display %d is unavailable. Using the primary display.",display);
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
    panel.animationBehavior = NSWindowAnimationBehaviorNone;
    panel.hasShadow = NO;
    panel.contentView.wantsLayer = YES;
    panel.contentView.layer.masksToBounds = YES;
    body = [[NSView alloc] initWithFrame:frame];
    [panel.contentView addSubview:body];
    NSView *root = body;
    root.wantsLayer = YES;
    root.layer.cornerRadius = 14;
    root.layer.backgroundColor = [NSColor colorWithWhite:0.04 alpha:0.84].CGColor;
    accent = [NSColor colorWithSRGBRed:0.48 green:0.94 blue:0.89 alpha:1];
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
    createRoutePanel(panel, displayIndex, debugOverlay);
    makeRim();
    place();
    id observer = [NSNotificationCenter.defaultCenter addObserverForName:NSApplicationDidChangeScreenParametersNotification
        object:nil queue:NSOperationQueue.mainQueue usingBlock:^(NSNotification *note){ refresh(); }];
    NSNotificationCenter *workspace = NSWorkspace.sharedWorkspace.notificationCenter;
    id spaces = [workspace addObserverForName:NSWorkspaceActiveSpaceDidChangeNotification
        object:nil queue:NSOperationQueue.mainQueue usingBlock:^(NSNotification *note){ refresh(); }];
    id apps = [workspace addObserverForName:NSWorkspaceDidActivateApplicationNotification
        object:nil queue:NSOperationQueue.mainQueue usingBlock:^(NSNotification *note){ refresh(); }];
    createStatusMenu();
    [NSApp run];
    removeStatusMenu();
    shown = NO;
    [workspace removeObserver:apps];
    [workspace removeObserver:spaces];
    [NSNotificationCenter.defaultCenter removeObserver:observer];
    [panel orderOut:nil];
  }
}

static void update(int state,const char *a,int x,const char *b,int y,const char *c,int z) {
  @autoreleasepool {
    NSArray *titles = @[@(a),@(b),@(c)];
    NSArray *values = @[@(x),@(y),@(z)];
    dispatch_async(dispatch_get_main_queue(), ^{
        if (state == 0) {
            shown = departing = NO;
            ++transitionID;
            [body.layer removeAnimationForKey:@"slide"];
            resetRim();
            [panel orderOut:nil];
            return;
        }
        if (state == 3) { depart(); return; }
        if (departing) {
            departing = NO;
            ++transitionID;
            resetRim();
        }
        for (int i=0;i<3;i++) {
            names[i].stringValue = titles[i];
            counts[i].stringValue = [values[i] intValue] ? [values[i] stringValue] : @"?";
        }
        slide(YES);
        if (state == 1) resetRim();
        if (state == 2) highlight();
    });
  }
}

static void finish(void) {
    dispatch_async(dispatch_get_main_queue(), ^{
        quitting = YES;
        if (!departing) stopApp();
    });
}
*/
import "C"

import (
	_ "embed"
	"runtime"
	"unsafe"

	"void_cascador/gui/routemap"
	"void_cascador/internal/geometry"
)

//go:embed assets/icon.png
var iconPNG []byte

func init() { runtime.LockOSThread() }

func Run(position Corner, display int, debug bool, quit func(), watch Watch) {
	notifications := loadNotificationPreference()
	menuNotifications = notifications
	menuMap = loadMapPreference()
	defer func() { menuMap = nil }()
	defer func() { menuNotifications = nil }()
	quitAction = quit
	defer func() { quitAction = nil }()
	corner := C.int(C.TopRight)
	switch position {
	case TopLeft:
		corner = C.TopLeft
	case TopCenter:
		corner = C.TopCenter
	}
	go func() {
		send := func(view View) {
			if view.State > Dismissing {
				return
			}
			cards := view.Cards
			var names [3]*C.char
			for i, c := range cards {
				names[i] = C.CString(c.Name)
				defer C.free(unsafe.Pointer(names[i]))
			}
			C.update(C.int(view.State), names[0], C.int(cards[0].Count), names[1], C.int(cards[1].Count), names[2], C.int(cards[2].Count))
		}
		send(View{State: Hidden})
		watch(send, func(tray Tray) {
			tip, remaining := C.CString(tray.Tip), C.CString(tray.Remaining)
			defer C.free(unsafe.Pointer(tip))
			defer C.free(unsafe.Pointer(remaining))
			var active C.int
			if tray.Active {
				active = 1
			}
			C.setTrayState(active, tip, remaining)
		}, notifications.filter(notify), func(rooms []geometry.Room) {
			if len(rooms) == 0 {
				C.setRoute(nil, 0, 0)
				return
			}
			img := routemap.Render(rooms, 2)
			C.setRoute(unsafe.Pointer(&img.Pix[0]), C.int(img.Bounds().Dx()), C.int(img.Bounds().Dy()))
		})
		C.finish()
	}()
	var diagnostics C.int
	if debug {
		diagnostics = 1
	}
	C.setAppIcon(unsafe.Pointer(&iconPNG[0]), C.ulong(len(iconPNG)))
	C.launch(corner, C.int(display), diagnostics)
}
