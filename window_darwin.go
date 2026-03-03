package main

/*
#cgo darwin LDFLAGS: -framework ApplicationServices -framework CoreFoundation
#include <ApplicationServices/ApplicationServices.h>
#include <CoreFoundation/CoreFoundation.h>
#include <stdbool.h>

static double clamp_double(double v, double minV, double maxV) {
	if (v < minV) {
		return minV;
	}
	if (v > maxV) {
		return maxV;
	}
	return v;
}

static bool pid_seen(const pid_t *seen, int seenCount, pid_t pid) {
	for (int i = 0; i < seenCount; i++) {
		if (seen[i] == pid) {
			return true;
		}
	}
	return false;
}

static int move_one_window(AXUIElementRef win, double dx, double dy, double minX, double minY, double maxX, double maxY) {
	if (!win) {
		return 0;
	}

	Boolean settable = false;
	if (AXUIElementIsAttributeSettable(win, kAXPositionAttribute, &settable) != kAXErrorSuccess || !settable) {
		return 0;
	}

	CFTypeRef posRef = NULL;
	if (AXUIElementCopyAttributeValue(win, kAXPositionAttribute, &posRef) != kAXErrorSuccess || !posRef) {
		return 0;
	}

	if (CFGetTypeID(posRef) != AXValueGetTypeID()) {
		CFRelease(posRef);
		return 0;
	}

	CGPoint pos;
	if (!AXValueGetValue((AXValueRef)posRef, kAXValueCGPointType, &pos)) {
		CFRelease(posRef);
		return 0;
	}
	CFRelease(posRef);

	CGSize size = CGSizeMake(500, 400);
	CFTypeRef sizeRef = NULL;
	if (AXUIElementCopyAttributeValue(win, kAXSizeAttribute, &sizeRef) == kAXErrorSuccess && sizeRef) {
		if (CFGetTypeID(sizeRef) == AXValueGetTypeID()) {
			CGSize extracted;
			if (AXValueGetValue((AXValueRef)sizeRef, kAXValueCGSizeType, &extracted)) {
				size = extracted;
			}
		}
		CFRelease(sizeRef);
	}

	double maxPosX = maxX - size.width;
	double maxPosY = maxY - size.height;
	if (maxPosX < minX) {
		maxPosX = minX;
	}
	if (maxPosY < minY) {
		maxPosY = minY;
	}

	double area = size.width * size.height;
	if (area < 1) {
		area = 320000;
	}
	double areaScale = 320000.0 / area;
	// Larger windows get heavier feel; smaller windows move more.
	double massScale = clamp_double(areaScale, 0.45, 1.90);
	double stepX = dx * massScale;
	double stepY = dy * massScale;

	double newX = pos.x + stepX;
	double newY = pos.y + stepY;
	if (newX < minX) {
		newX = minX;
	}
	if (newX > maxPosX) {
		newX = maxPosX;
	}
	if (newY < minY) {
		newY = minY;
	}
	if (newY > maxPosY) {
		newY = maxPosY;
	}

	CGPoint nextPos = CGPointMake(newX, newY);
	AXValueRef nextPosRef = AXValueCreate(kAXValueCGPointType, &nextPos);
	if (!nextPosRef) {
		return 0;
	}
	int moved = 0;
	if (AXUIElementSetAttributeValue(win, kAXPositionAttribute, nextPosRef) == kAXErrorSuccess) {
		moved = 1;
	}
	CFRelease(nextPosRef);
	return moved;
}

static void move_windows_for_pid(pid_t pid, double dx, double dy, double minX, double minY, double maxX, double maxY, int *moved, int moveLimit) {
	AXUIElementRef app = AXUIElementCreateApplication(pid);
	if (!app) {
		return;
	}

	CFTypeRef windowsRef = NULL;
	AXError windowsErr = AXUIElementCopyAttributeValue(app, kAXWindowsAttribute, &windowsRef);
	if (windowsErr != kAXErrorSuccess || !windowsRef || CFGetTypeID(windowsRef) != CFArrayGetTypeID()) {
		if (windowsRef) {
			CFRelease(windowsRef);
		}
		CFRelease(app);
		return;
	}

	CFArrayRef windows = (CFArrayRef)windowsRef;
	CFIndex count = CFArrayGetCount(windows);
	for (CFIndex i = 0; i < count; i++) {
		if (*moved >= moveLimit) {
			break;
		}

		AXUIElementRef win = (AXUIElementRef)CFArrayGetValueAtIndex(windows, i);
		(*moved) += move_one_window(win, dx, dy, minX, minY, maxX, maxY);
	}

	CFRelease(windowsRef);
	CFRelease(app);
}

static int nudge_visible_windows(double dx, double dy, int selfPid, int moveLimit) {
	if (moveLimit <= 0) {
		return 0;
	}

	CFArrayRef windowList = CGWindowListCopyWindowInfo(kCGWindowListOptionOnScreenOnly, kCGNullWindowID);
	if (!windowList) {
		return 0;
	}

	CGRect bounds = CGDisplayBounds(CGMainDisplayID());
	double minX = bounds.origin.x;
	double minY = bounds.origin.y;
	double maxX = bounds.origin.x + bounds.size.width - 1;
	double maxY = bounds.origin.y + bounds.size.height - 1;

	pid_t seenPids[512];
	int seenCount = 0;
	int moved = 0;

	CFIndex count = CFArrayGetCount(windowList);
	for (CFIndex i = 0; i < count; i++) {
		if (moved >= moveLimit || seenCount >= 512) {
			break;
		}

		CFDictionaryRef info = (CFDictionaryRef)CFArrayGetValueAtIndex(windowList, i);
		if (!info || CFGetTypeID(info) != CFDictionaryGetTypeID()) {
			continue;
		}

		CFNumberRef layerRef = (CFNumberRef)CFDictionaryGetValue(info, kCGWindowLayer);
		int layer = 1;
		if (!layerRef || !CFNumberGetValue(layerRef, kCFNumberIntType, &layer) || layer != 0) {
			continue;
		}

		CFNumberRef pidRef = (CFNumberRef)CFDictionaryGetValue(info, kCGWindowOwnerPID);
		int pidValue = 0;
		if (!pidRef || !CFNumberGetValue(pidRef, kCFNumberIntType, &pidValue)) {
			continue;
		}

		pid_t pid = (pid_t)pidValue;
		if (pid <= 0 || pid == (pid_t)selfPid || pid_seen(seenPids, seenCount, pid)) {
			continue;
		}

		seenPids[seenCount++] = pid;
		move_windows_for_pid(pid, dx, dy, minX, minY, maxX, maxY, &moved, moveLimit);
	}

	CFRelease(windowList);
	return moved;
}

static int nudge_focused_window(double dx, double dy, int selfPid) {
	AXUIElementRef system = AXUIElementCreateSystemWide();
	if (!system) {
		return 0;
	}

	CFTypeRef appRef = NULL;
	if (AXUIElementCopyAttributeValue(system, kAXFocusedApplicationAttribute, &appRef) != kAXErrorSuccess || !appRef) {
		CFRelease(system);
		return 0;
	}
	if (CFGetTypeID(appRef) != AXUIElementGetTypeID()) {
		CFRelease(appRef);
		CFRelease(system);
		return 0;
	}

	AXUIElementRef app = (AXUIElementRef)appRef;
	pid_t focusedPid = 0;
	if (AXUIElementGetPid(app, &focusedPid) != kAXErrorSuccess || focusedPid <= 0 || focusedPid == (pid_t)selfPid) {
		CFRelease(appRef);
		CFRelease(system);
		return 0;
	}

	CFTypeRef winRef = NULL;
	if (AXUIElementCopyAttributeValue(app, kAXFocusedWindowAttribute, &winRef) != kAXErrorSuccess || !winRef) {
		CFRelease(appRef);
		CFRelease(system);
		return 0;
	}
	if (CFGetTypeID(winRef) != AXUIElementGetTypeID()) {
		CFRelease(winRef);
		CFRelease(appRef);
		CFRelease(system);
		return 0;
	}

	CGRect bounds = CGDisplayBounds(CGMainDisplayID());
	double minX = bounds.origin.x;
	double minY = bounds.origin.y;
	double maxX = bounds.origin.x + bounds.size.width - 1;
	double maxY = bounds.origin.y + bounds.size.height - 1;

	int moved = move_one_window((AXUIElementRef)winRef, dx, dy, minX, minY, maxX, maxY);
	CFRelease(winRef);
	CFRelease(appRef);
	CFRelease(system);
	return moved;
}

static int accessibility_trusted(int prompt) {
	if (prompt) {
		const void *keys[] = { kAXTrustedCheckOptionPrompt };
		const void *values[] = { kCFBooleanTrue };
		CFDictionaryRef options = CFDictionaryCreate(
			kCFAllocatorDefault,
			keys,
			values,
			1,
			&kCFCopyStringDictionaryKeyCallBacks,
			&kCFTypeDictionaryValueCallBacks
		);
		if (!options) {
			return 0;
		}
		Boolean trusted = AXIsProcessTrustedWithOptions(options);
		CFRelease(options);
		return trusted ? 1 : 0;
	}

	return AXIsProcessTrusted() ? 1 : 0;
}
*/
import "C"

import "os"

func IsAccessibilityTrusted(prompt bool) bool {
	p := C.int(0)
	if prompt {
		p = 1
	}
	return C.accessibility_trusted(p) != 0
}

func NudgeVisibleWindows(dx, dy float64, moveLimit int) int {
	if moveLimit <= 0 {
		moveLimit = 20
	}
	return int(C.nudge_visible_windows(
		C.double(dx),
		C.double(dy),
		C.int(os.Getpid()),
		C.int(moveLimit),
	))
}

func NudgeFocusedWindow(dx, dy float64) bool {
	return C.nudge_focused_window(
		C.double(dx),
		C.double(dy),
		C.int(os.Getpid()),
	) != 0
}
