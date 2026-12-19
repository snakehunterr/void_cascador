#import <Cocoa/Cocoa.h>

extern int menuMapState(int toggle);
extern void overlayLog(int warn, char *message);

static NSPanel *routePanel;
static NSImage *routeImage;
static NSUInteger routeDisplay;
static BOOL routeDebug;

void refreshRoute(void) {
    if (!routeImage || !menuMapState(0)) {
        [routePanel orderOut:nil];
        return;
    }
    NSArray<NSScreen *> *screens = NSScreen.screens;
    NSScreen *screen = routeDisplay < screens.count ? screens[routeDisplay] : screens.firstObject;
    if (!screen) return;
    const CGFloat margin = 16;
    NSRect area = screen.visibleFrame;
    NSSize size = routeImage.size;
    CGFloat scale = MIN(1, MIN(NSHeight(area)*0.58 / size.height, (NSWidth(area)-2*margin)/size.width));
    NSRect frame = NSMakeRect(NSMinX(screen.frame)+margin, NSMinY(screen.frame)+margin,
                              round(size.width*scale), round(size.height*scale));
    if (!NSEqualRects(routePanel.frame,frame)) [routePanel setFrame:frame display:YES];
    [routePanel orderFrontRegardless];
    if (routeDebug) {
        NSString *message = [NSString stringWithFormat:@"[map] visible=%d clickThrough=%d frame=%@ screen=%@ area=%@",
            routePanel.visible, routePanel.ignoresMouseEvents, NSStringFromRect(routePanel.frame),
            NSStringFromRect(screen.frame), NSStringFromRect(area)];
        overlayLog(0,(char *)message.UTF8String);
    }
}

void createRoutePanel(NSPanel *cards, NSUInteger display, BOOL debug) {
    routeDebug = debug;
    routeDisplay = display;
    routePanel = [[NSPanel alloc] initWithContentRect:NSMakeRect(0,0,1,1)
        styleMask:cards.styleMask backing:NSBackingStoreBuffered defer:NO];
    routePanel.ignoresMouseEvents = YES;
    routePanel.hidesOnDeactivate = NO;
    routePanel.opaque = NO;
    routePanel.backgroundColor = NSColor.clearColor;
    routePanel.level = cards.level;
    routePanel.collectionBehavior = cards.collectionBehavior;
    routePanel.animationBehavior = NSWindowAnimationBehaviorNone;
    routePanel.hasShadow = NO;
    NSImageView *image = [[NSImageView alloc] initWithFrame:routePanel.contentView.bounds];
    image.imageScaling = NSImageScaleProportionallyUpOrDown;
    routePanel.contentView = image;
}

void setRoute(const void *pixels, int width, int height) {
    @autoreleasepool {
        NSImage *image = nil;
        if (pixels) {
            NSBitmapImageRep *rep = [[NSBitmapImageRep alloc] initWithBitmapDataPlanes:NULL
                pixelsWide:width pixelsHigh:height bitsPerSample:8 samplesPerPixel:4 hasAlpha:YES
                isPlanar:NO colorSpaceName:NSDeviceRGBColorSpace bytesPerRow:width*4 bitsPerPixel:32];
            if (!rep.bitmapData) return;
            memcpy(rep.bitmapData,pixels,width*height*4);
            image = [[NSImage alloc] initWithSize:NSMakeSize(width/2.0,height/2.0)];
            [image addRepresentation:rep];
        }
        dispatch_async(dispatch_get_main_queue(), ^{
            routeImage = image;
            [(NSImageView *)routePanel.contentView setImage:routeImage];
            refreshRoute();
        });
    }
}
