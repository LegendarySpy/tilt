package main

/*
#cgo darwin LDFLAGS: -framework ApplicationServices
#include <ApplicationServices/ApplicationServices.h>

static void getMousePosition(double *x, double *y) {
	CGEventRef event = CGEventCreate(NULL);
	if (!event) {
		*x = 0;
		*y = 0;
		return;
	}
	CGPoint p = CGEventGetLocation(event);
	CFRelease(event);
	*x = p.x;
	*y = p.y;
}

static void moveMouseAbs(double x, double y) {
	CGPoint p = CGPointMake(x, y);
	CGEventRef moveEvent = CGEventCreateMouseEvent(NULL, kCGEventMouseMoved, p, kCGMouseButtonLeft);
	if (!moveEvent) {
		return;
	}
	CGEventPost(kCGHIDEventTap, moveEvent);
	CFRelease(moveEvent);
}

static void getMainDisplayBounds(double *minX, double *minY, double *maxX, double *maxY) {
	CGRect bounds = CGDisplayBounds(CGMainDisplayID());
	*minX = bounds.origin.x;
	*minY = bounds.origin.y;
	*maxX = bounds.origin.x + bounds.size.width - 1;
	*maxY = bounds.origin.y + bounds.size.height - 1;
}
*/
import "C"

func GetMousePosition() (float64, float64) {
	var x C.double
	var y C.double
	C.getMousePosition(&x, &y)
	return float64(x), float64(y)
}

func MoveMouseAbs(x, y float64) {
	C.moveMouseAbs(C.double(x), C.double(y))
}

func MainDisplayBounds() (minX, minY, maxX, maxY float64) {
	var cMinX C.double
	var cMinY C.double
	var cMaxX C.double
	var cMaxY C.double
	C.getMainDisplayBounds(&cMinX, &cMinY, &cMaxX, &cMaxY)
	return float64(cMinX), float64(cMinY), float64(cMaxX), float64(cMaxY)
}
