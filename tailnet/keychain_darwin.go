package tailnet

/*
#cgo LDFLAGS: -framework Security -framework CoreFoundation
#include <Security/Security.h>
#include <CoreFoundation/CoreFoundation.h>
#include <stdlib.h>

static CFMutableDictionaryRef keyQuery(const char *service, const char *account) {
 CFMutableDictionaryRef q = CFDictionaryCreateMutable(NULL, 0, &kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);
 CFDictionarySetValue(q, kSecClass, kSecClassGenericPassword);
 CFStringRef name = CFStringCreateWithCString(NULL, service, kCFStringEncodingUTF8);
 CFDictionarySetValue(q, kSecAttrService, name);
 CFRelease(name);
 CFDictionarySetValue(q, kSecUseDataProtectionKeychain, kCFBooleanTrue);
 if (account) {
  CFStringRef a = CFStringCreateWithCString(NULL, account, kCFStringEncodingUTF8);
  CFDictionarySetValue(q, kSecAttrAccount, a);
  CFRelease(a);
 }
 return q;
}
static OSStatus keyRead(const char *service, const char *account, CFDataRef *out) {
 CFMutableDictionaryRef q = keyQuery(service, account);
 CFDictionarySetValue(q, kSecReturnData, kCFBooleanTrue);
 OSStatus result = SecItemCopyMatching(q, (CFTypeRef *)out);
 CFRelease(q);
 return result;
}
static OSStatus keyWrite(const char *service, const char *account, const UInt8 *bytes, size_t count, int remove) {
 CFMutableDictionaryRef q = keyQuery(service, account);
 OSStatus result;
 if (remove) {
  result = SecItemDelete(q);
  if (result == errSecItemNotFound) result = errSecSuccess;
 } else {
  CFDataRef data = CFDataCreate(NULL, bytes, count);
  const void *keys[] = {kSecValueData};
  const void *values[] = {data};
  CFDictionaryRef update = CFDictionaryCreate(NULL, keys, values, 1, &kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);
  result = SecItemUpdate(q, update);
  if (result == errSecItemNotFound) {
   CFDictionarySetValue(q, kSecValueData, data);
   CFDictionarySetValue(q, kSecAttrAccessible, kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly);
   result = SecItemAdd(q, NULL);
  }
  CFRelease(update);
  CFRelease(data);
 }
 CFRelease(q);
 return result;
}
*/
import "C"

import (
	"fmt"
	"strings"
	"tailscale.com/ipn"
	"unsafe"
)

// Keychain is a dedicated Data Protection Keychain service for a single node.
type Keychain string

func (s Keychain) ReadState(key ipn.StateKey) ([]byte, error) {
	if s == "" || strings.ContainsRune(string(s), 0) {
		return nil, fmt.Errorf("invalid Keychain service")
	}
	service := C.CString(string(s))
	defer C.free(unsafe.Pointer(service))
	k := C.CString(string(key))
	defer C.free(unsafe.Pointer(k))
	var data C.CFDataRef
	status := C.keyRead(service, k, &data)
	if status == C.errSecItemNotFound {
		return nil, ipn.ErrStateNotExist
	}
	if status != 0 {
		return nil, fmt.Errorf("Tailscale Keychain read (%d)", status)
	}
	defer C.CFRelease(C.CFTypeRef(data))
	return C.GoBytes(unsafe.Pointer(C.CFDataGetBytePtr(data)), C.int(C.CFDataGetLength(data))), nil
}

func (s Keychain) WriteState(key ipn.StateKey, data []byte) error {
	if s == "" || strings.ContainsRune(string(s), 0) {
		return fmt.Errorf("invalid Keychain service")
	}
	service := C.CString(string(s))
	defer C.free(unsafe.Pointer(service))
	k := C.CString(string(key))
	defer C.free(unsafe.Pointer(k))
	var remove C.int
	if data == nil {
		remove = 1
	}
	status := C.keyWrite(service, k, (*C.UInt8)(unsafe.Pointer(unsafe.SliceData(data))), C.size_t(len(data)), remove)
	if status != 0 {
		return fmt.Errorf("Tailscale Keychain write (%d)", status)
	}
	return nil
}

func (s Keychain) Forget() error {
	if s == "" || strings.ContainsRune(string(s), 0) {
		return fmt.Errorf("invalid Keychain service")
	}
	service := C.CString(string(s))
	defer C.free(unsafe.Pointer(service))
	if status := C.keyWrite(service, nil, nil, 0, 1); status != 0 {
		return fmt.Errorf("Tailscale Keychain removal (%d)", status)
	}
	return nil
}
