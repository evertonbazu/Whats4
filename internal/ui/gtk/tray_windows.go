package gtkui

/*
#cgo LDFLAGS: -lshell32 -luser32
#define WIN32_LEAN_AND_MEAN
#include <stdint.h>
#include <windows.h>
#include <shellapi.h>
#include <gio/gio.h>

// A hidden top-level window gets Explorer's TaskbarCreated broadcast as
// well as our notification callbacks. GTK pumps its messages on the UI thread.
typedef struct {
 NOTIFYICONDATAW icon;
 HMENU menu;
 UINT restart;
 GActionGroup *actions;
} W4LTray;

enum { WHATS4_NOTIFY=WM_APP+1, WHATS4_SHOW=1, WHATS4_HIDE, WHATS4_QUIT };

static LRESULT CALLBACK whats4_tray_proc(HWND hwnd, UINT msg, WPARAM wp, LPARAM lp) {
 W4LTray *t=(W4LTray*)GetWindowLongPtrW(hwnd, GWLP_USERDATA);
 if(!t) return DefWindowProcW(hwnd,msg,wp,lp);
 if(msg == t->restart && t->restart != 0) {
  if(!Shell_NotifyIconW(NIM_ADD,&t->icon))
   g_action_group_activate_action(t->actions,"tray-lost",NULL);
  else
   g_action_group_activate_action(t->actions,"tray-ready",NULL);
  return 0;
 }
 if(msg==WM_CLOSE) return 0;
 if(msg!=WHATS4_NOTIFY) return DefWindowProcW(hwnd,msg,wp,lp);
 UINT item=0;
 if(lp==WM_LBUTTONUP) item=WHATS4_SHOW;
 if(lp==WM_RBUTTONUP) {
  POINT pt;
  if(!GetCursorPos(&pt)) return 0;
  SetForegroundWindow(hwnd);
  item=TrackPopupMenu(t->menu,TPM_RETURNCMD|TPM_RIGHTBUTTON,pt.x,pt.y,0,hwnd,NULL);
  PostMessageW(hwnd,WM_NULL,0,0);
 }
 if(item==WHATS4_SHOW) g_action_group_activate_action(t->actions,"tray-show",NULL);
 if(item==WHATS4_HIDE) g_action_group_activate_action(t->actions,"tray-hide",NULL);
 if(item==WHATS4_QUIT) g_action_group_activate_action(t->actions,"tray-quit",NULL);
 return 0;
}

static void whats4_tray_free(W4LTray *t) {
 if(t->icon.hWnd) {
  SetWindowLongPtrW(t->icon.hWnd,GWLP_USERDATA,0);
  Shell_NotifyIconW(NIM_DELETE,&t->icon);
  DestroyWindow(t->icon.hWnd);
 }
 if(t->menu) DestroyMenu(t->menu);
 g_free(t);
}

static W4LTray *whats4_tray_new(uintptr_t app, const WCHAR *show, const WCHAR *hide, const WCHAR *quit, const WCHAR *tip) {
 HINSTANCE instance=GetModuleHandleW(NULL);
 WNDCLASSW cls={0};
 cls.hInstance=instance;
 cls.lpfnWndProc=whats4_tray_proc;
 cls.lpszClassName=L"Whats4Tray";
 if(!RegisterClassW(&cls) && GetLastError()!=ERROR_CLASS_ALREADY_EXISTS) return NULL;
 W4LTray *t=g_new0(W4LTray,1);
 t->actions=G_ACTION_GROUP((gpointer)app);
 t->restart=RegisterWindowMessageW(L"TaskbarCreated");
 t->menu=CreatePopupMenu();
 if(!t->menu || !AppendMenuW(t->menu,MF_STRING,WHATS4_SHOW,show) ||
    !AppendMenuW(t->menu,MF_STRING,WHATS4_HIDE,hide) ||
    !AppendMenuW(t->menu,MF_SEPARATOR,0,NULL) ||
    !AppendMenuW(t->menu,MF_STRING,WHATS4_QUIT,quit)) goto fail;
 t->icon.cbSize=sizeof(t->icon);
 t->icon.uID=1;
 t->icon.uFlags=NIF_ICON|NIF_MESSAGE|NIF_TIP;
 t->icon.uCallbackMessage=WHATS4_NOTIFY;
 t->icon.hIcon=LoadImageW(instance,MAKEINTRESOURCEW(1),IMAGE_ICON,
     GetSystemMetrics(SM_CXSMICON),GetSystemMetrics(SM_CYSMICON),LR_SHARED);
 if(!t->icon.hIcon) goto fail;
 lstrcpynW(t->icon.szTip,tip,ARRAYSIZE(t->icon.szTip));
 t->icon.hWnd=CreateWindowExW(WS_EX_TOOLWINDOW,cls.lpszClassName,L"",WS_POPUP,
                              0,0,0,0,NULL,NULL,instance,NULL);
 if(!t->icon.hWnd) goto fail;
 SetWindowLongPtrW(t->icon.hWnd,GWLP_USERDATA,(LONG_PTR)t);
 if(Shell_NotifyIconW(NIM_ADD,&t->icon)) return t;
fail:
 whats4_tray_free(t);
 return NULL;
}
*/
import "C"

import (
	"log"
	"unsafe"

	coreglib "github.com/diamondburned/gotk4/pkg/core/glib"
	"github.com/diamondburned/gotk4/pkg/gio/v2"
	"github.com/diamondburned/gotk4/pkg/glib/v2"
	"golang.org/x/sys/windows"

	"github.com/evertonbazu/whats4/internal/i18n"
	"github.com/evertonbazu/whats4/internal/model"
)

func windowsTray(u *ui) func() {
	label := func(s string) *C.WCHAR {
		p, _ := windows.UTF16PtrFromString(s)
		return (*C.WCHAR)(unsafe.Pointer(p))
	}
	tray := C.whats4_tray_new(C.uintptr_t(coreglib.InternObject(u.app).Native()),
		label(i18n.T("Show")), label(i18n.T("Hide")), label(i18n.T("Quit")), label(u.accountTitle()))
	if tray == nil {
		log.Print("Windows notification icon unavailable, closing the window will quit")
		return nil
	}
	commands := map[string]model.WindowCommand{
		"tray-show":  model.WindowShow,
		"tray-hide":  model.WindowHide,
		"tray-quit":  model.WindowQuit,
		"tray-lost":  model.WindowShow,
		"tray-ready": model.WindowShow,
	}
	for name, cmd := range commands {
		action := gio.NewSimpleAction(name, nil)
		action.ConnectActivate(func(*glib.Variant) {
			switch name {
			case "tray-lost":
				u.trayRunning = false
			case "tray-ready":
				u.trayRunning = true
				return
			}
			u.windowCommand(cmd)
		})
		u.app.AddAction(action)
	}
	u.trayRunning = true
	return func() {
		C.whats4_tray_free(tray)
		for name := range commands {
			u.app.RemoveAction(name)
		}
	}
}
