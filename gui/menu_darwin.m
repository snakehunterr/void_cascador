#import <Cocoa/Cocoa.h>

extern void menuQuit(void);
extern int menuMapState(int toggle);
extern void refreshRoute(void);
extern int menuNotificationState(int toggle);

@interface VCCMenuActions : NSObject
- (void)toggleMap:(NSMenuItem *)item;
- (void)quit:(id)sender;
- (void)toggleNotifications:(NSMenuItem *)item;
@end

@implementation VCCMenuActions
- (void)toggleMap:(NSMenuItem *)item {
    item.state = menuMapState(1) ? NSControlStateValueOn : NSControlStateValueOff;
    refreshRoute();
}
- (void)toggleNotifications:(NSMenuItem *)item {
    item.state = menuNotificationState(1) ? NSControlStateValueOn : NSControlStateValueOff;
}
- (void)quit:(id)sender {
    menuQuit();
}
@end

static NSStatusItem *statusItem;
static VCCMenuActions *actions;
static NSImage *appIcon;
static NSImage *normalIcon, *activeIcon;
static NSMenuItem *details, *remainingTime, *separator;

void setTrayState(int active, const char *tip, const char *remaining) {
    @autoreleasepool {
        NSString *text = @(tip), *countdown = @(remaining);
        dispatch_async(dispatch_get_main_queue(), ^{
            statusItem.button.image = active ? activeIcon : normalIcon;
            statusItem.button.toolTip = text;
            statusItem.button.accessibilityLabel = text;
            details.title = text;
            details.hidden = NO;
            remainingTime.title = countdown;
            remainingTime.hidden = !active;
            separator.hidden = NO;
        });
    }
}


void setAppIcon(const void *bytes, unsigned long length) {
    NSData *data = [NSData dataWithBytes:bytes length:length];
    appIcon = [[NSImage alloc] initWithData:data];
    appIcon.template = NO;
}

void createStatusMenu(void) {
    actions = [VCCMenuActions new];
    statusItem = [NSStatusBar.systemStatusBar statusItemWithLength:NSSquareStatusItemLength];
    NSImage *image = [appIcon copy];
    if (image) {
        image.size = NSMakeSize(18,18);
        image.template = NO;
        NSApp.applicationIconImage = appIcon;
    } else {
        image = [NSImage imageWithSystemSymbolName:@"square.stack.3d.up" accessibilityDescription:@"Void Cascador"];
        image.template = YES;
    }
    image.accessibilityDescription = @"Void Cascador";
    normalIcon = image;
    activeIcon = [NSImage imageWithSize:NSMakeSize(18,18) flipped:NO drawingHandler:^BOOL(NSRect rect) {
        [image drawInRect:rect];
        NSBezierPath *diamond = [NSBezierPath bezierPath];
        [diamond moveToPoint:NSMakePoint(13, 0.8)];
        [diamond lineToPoint:NSMakePoint(17.2, 5)];
        [diamond lineToPoint:NSMakePoint(13, 9.2)];
        [diamond lineToPoint:NSMakePoint(8.8, 5)];
        [diamond closePath];
        [[NSColor colorWithSRGBRed:1 green:0.82 blue:0.22 alpha:1] setFill];
        [diamond fill];
        [[NSColor colorWithWhite:0.12 alpha:1] setStroke];
        diamond.lineWidth = 1;
        [diamond stroke];
        return YES;
    }];
    statusItem.button.image = image;
    if (!image) statusItem.button.title = @"VC";
    statusItem.button.toolTip = @"Void Cascador";
    NSMenu *menu = [[NSMenu alloc] initWithTitle:@"Void Cascador"];
    NSMenuItem *quit = [[NSMenuItem alloc] initWithTitle:@"Выход" action:@selector(quit:) keyEquivalent:@""];
    quit.target = actions;
    details = [menu addItemWithTitle:@"" action:nil keyEquivalent:@""];
    remainingTime = [menu addItemWithTitle:@"" action:nil keyEquivalent:@""];
    separator = [NSMenuItem separatorItem];
    [menu addItem:separator];
    details.hidden = remainingTime.hidden = separator.hidden = YES;
    NSMenuItem *notifications = [menu addItemWithTitle:@"Уведомления о разломах" action:@selector(toggleNotifications:) keyEquivalent:@""];
    notifications.target = actions;
    notifications.state = menuNotificationState(0) ? NSControlStateValueOn : NSControlStateValueOff;
    NSMenuItem *map = [menu addItemWithTitle:@"Показывать карту" action:@selector(toggleMap:) keyEquivalent:@""];
    map.target = actions;
    map.state = menuMapState(0) ? NSControlStateValueOn : NSControlStateValueOff;
    [menu addItem:quit];
    statusItem.menu = menu;
}

void removeStatusMenu(void) {
    [NSStatusBar.systemStatusBar removeStatusItem:statusItem];
    statusItem = nil;
    actions = nil;
    normalIcon = activeIcon = nil;
    details = remainingTime = separator = nil;
}
