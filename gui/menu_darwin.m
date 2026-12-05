#import <Cocoa/Cocoa.h>

extern void menuQuit(void);

@interface VCCMenuActions : NSObject
- (void)quit:(id)sender;
@end

@implementation VCCMenuActions
- (void)quit:(id)sender {
    menuQuit();
}
@end

static NSStatusItem *statusItem;
static VCCMenuActions *actions;
static NSImage *appIcon;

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
    statusItem.button.image = image;
    if (!image) statusItem.button.title = @"VC";
    statusItem.button.toolTip = @"Void Cascador";
    NSMenu *menu = [[NSMenu alloc] initWithTitle:@"Void Cascador"];
    NSMenuItem *quit = [[NSMenuItem alloc] initWithTitle:@"Выход" action:@selector(quit:) keyEquivalent:@""];
    quit.target = actions;
    [menu addItem:quit];
    statusItem.menu = menu;
}

void removeStatusMenu(void) {
    [NSStatusBar.systemStatusBar removeStatusItem:statusItem];
    statusItem = nil;
    actions = nil;
}
