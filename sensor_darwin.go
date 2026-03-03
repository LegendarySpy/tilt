package main

/*
#cgo darwin LDFLAGS: -framework IOKit -framework CoreFoundation
#include <CoreFoundation/CoreFoundation.h>
#include <IOKit/IOKitLib.h>
#include <IOKit/hid/IOHIDLib.h>
#include <mach/mach.h>
#include <stdint.h>
#include <string.h>

#ifndef kIOMainPortDefault
#define kIOMainPortDefault kIOMasterPortDefault
#endif

#define APPLE_VENDOR_USAGE_PAGE 0xFF00
#define ACCELEROMETER_USAGE 3

extern void goHandleRawAccel(int32_t x, int32_t y, int32_t z);

typedef struct {
	IOHIDDeviceRef device;
	uint8_t report[64];
	CFRunLoopRef runLoop;
	int running;
} sensor_state_t;

static sensor_state_t gSensor = {0};

static io_service_t findAccelerometerService(void) {
	io_iterator_t iterator = 0;
	io_service_t service = MACH_PORT_NULL;
	io_service_t selected = MACH_PORT_NULL;
	CFMutableDictionaryRef matching = IOServiceMatching("AppleSPUHIDDevice");
	if (!matching) {
		return MACH_PORT_NULL;
	}
	if (IOServiceGetMatchingServices(kIOMainPortDefault, matching, &iterator) != KERN_SUCCESS) {
		return MACH_PORT_NULL;
	}

	while ((service = IOIteratorNext(iterator)) != MACH_PORT_NULL) {
		CFMutableDictionaryRef properties = NULL;
		if (IORegistryEntryCreateCFProperties(service, &properties, kCFAllocatorDefault, 0) == KERN_SUCCESS && properties) {
			CFTypeRef usagePageRef = CFDictionaryGetValue(properties, CFSTR("PrimaryUsagePage"));
			CFTypeRef usageRef = CFDictionaryGetValue(properties, CFSTR("PrimaryUsage"));
			int usagePage = -1;
			int usage = -1;
			if (usagePageRef && CFGetTypeID(usagePageRef) == CFNumberGetTypeID()) {
				CFNumberGetValue((CFNumberRef)usagePageRef, kCFNumberIntType, &usagePage);
			}
			if (usageRef && CFGetTypeID(usageRef) == CFNumberGetTypeID()) {
				CFNumberGetValue((CFNumberRef)usageRef, kCFNumberIntType, &usage);
			}
			CFRelease(properties);
			if (usagePage == APPLE_VENDOR_USAGE_PAGE && usage == ACCELEROMETER_USAGE) {
				selected = service;
				break;
			}
		}
		IOObjectRelease(service);
	}

	IOObjectRelease(iterator);
	return selected;
}

static void reportCallback(void *context, IOReturn result, void *sender, IOHIDReportType type, uint32_t reportID, uint8_t *report, CFIndex reportLength) {
	if (result != kIOReturnSuccess || type != kIOHIDReportTypeInput || reportLength < 18) {
		return;
	}
	int32_t x = 0;
	int32_t y = 0;
	int32_t z = 0;
	memcpy(&x, report + 6, sizeof(int32_t));
	memcpy(&y, report + 10, sizeof(int32_t));
	memcpy(&z, report + 14, sizeof(int32_t));
	goHandleRawAccel(x, y, z);
}

static int sensor_start(void) {
	if (gSensor.running) {
		return 0;
	}

	io_service_t service = findAccelerometerService();
	if (service == MACH_PORT_NULL) {
		return -1;
	}

	IOHIDDeviceRef device = IOHIDDeviceCreate(kCFAllocatorDefault, service);
	IOObjectRelease(service);
	if (!device) {
		return -2;
	}

	if (IOHIDDeviceOpen(device, kIOHIDOptionsTypeNone) != kIOReturnSuccess) {
		CFRelease(device);
		return -3;
	}

	gSensor.device = device;
	gSensor.runLoop = CFRunLoopGetCurrent();
	gSensor.running = 1;

	IOHIDDeviceRegisterInputReportCallback(
		device,
		gSensor.report,
		sizeof(gSensor.report),
		reportCallback,
		NULL
	);
	IOHIDDeviceScheduleWithRunLoop(device, gSensor.runLoop, kCFRunLoopDefaultMode);
	CFRunLoopRun();

	IOHIDDeviceUnscheduleFromRunLoop(device, gSensor.runLoop, kCFRunLoopDefaultMode);
	IOHIDDeviceClose(device, kIOHIDOptionsTypeNone);
	CFRelease(device);
	gSensor.device = NULL;
	gSensor.runLoop = NULL;
	gSensor.running = 0;
	return 0;
}

static void sensor_stop(void) {
	if (gSensor.runLoop != NULL) {
		CFRunLoopStop(gSensor.runLoop);
	}
}
*/
import "C"

import (
	"fmt"
	"runtime"
	"sync"
)

// RawAccel is reported in "g" units after applying the 1/65536 scale.
type RawAccel struct {
	X float64
	Y float64
	Z float64
}

var (
	sensorOnce sync.Once
	sensorCh   = make(chan RawAccel, 256)
	sensorErr  = make(chan error, 1)
)

//export goHandleRawAccel
func goHandleRawAccel(x C.int32_t, y C.int32_t, z C.int32_t) {
	sample := RawAccel{
		X: float64(int32(x)) / 65536.0,
		Y: float64(int32(y)) / 65536.0,
		Z: float64(int32(z)) / 65536.0,
	}
	select {
	case sensorCh <- sample:
	default:
		<-sensorCh
		sensorCh <- sample
	}
}

func StartSensor() (<-chan RawAccel, <-chan error) {
	sensorOnce.Do(func() {
		go func() {
			runtime.LockOSThread()
			code := int(C.sensor_start())
			if code != 0 {
				sensorErr <- fmt.Errorf("failed to start AppleSPUHIDDevice sensor (code=%d)", code)
			}
			close(sensorErr)
		}()
	})
	return sensorCh, sensorErr
}

func StopSensor() {
	C.sensor_stop()
}
