//go:build linux && !handheld

package main

/*
#cgo LDFLAGS: -l:libgtk-3.so.0 -l:libglib-2.0.so.0
#include <stdlib.h>
// Only the public GTK 3 ABI is used, so the build needs no GTK development kit.
extern int gtk_init_check(int *, char ***);
extern void *gtk_file_chooser_dialog_new(const char *, void *, int, const char *, ...);
extern char *gtk_file_chooser_get_filename(void *);
extern void *gtk_message_dialog_new(void *, int, int, int, const char *, ...);
extern void gtk_message_dialog_format_secondary_text(void *, const char *, ...);
extern void gtk_window_set_title(void *, const char *);
extern void gtk_window_set_deletable(void *, int);
extern void gtk_dialog_add_button(void *, const char *, int);
extern void gtk_dialog_set_default_response(void *, int);
extern int gtk_dialog_run(void *);
extern void gtk_widget_show_all(void *);
extern void gtk_widget_destroy(void *);
extern int gtk_events_pending(void);
extern int gtk_main_iteration(void);
extern void g_free(void *);
static void pump(void){while(gtk_events_pending()) gtk_main_iteration();}
static char *pick_game(void) {
    void *dlg=gtk_file_chooser_dialog_new("Carmageddon II  /  Select your installed GOG folder",NULL,2,
        "_Cancel",-6,"_Prepare for R36S",-3,NULL);
    gtk_dialog_set_default_response(dlg,-3);
    char *result=NULL;
    if(gtk_dialog_run(dlg)==-3) result=gtk_file_chooser_get_filename(dlg);
    gtk_widget_destroy(dlg); pump(); return result;
}
static int notify_user(char *text,int success){
    void *dlg=gtk_message_dialog_new(NULL,0,success?0:1,0,"%s",success?"Ready for your R36S":"Check the game folder");
    gtk_window_set_title(dlg,"Carmageddon II  /  R36S card setup");
    gtk_message_dialog_format_secondary_text(dlg,"%s",text);
    if(!success)gtk_dialog_add_button(dlg,"_Cancel",-6);
    gtk_dialog_add_button(dlg,success?"_Open folder":"_Choose again",-3);
    gtk_dialog_set_default_response(dlg,-3);
    int value=gtk_dialog_run(dlg);
    gtk_widget_destroy(dlg); pump();return value;
}
static void *bar;
static void start_status(void){
    bar=gtk_message_dialog_new(NULL,0,0,0,"%s","Preparing Carmageddon II for R36S");
    gtk_window_set_title(bar,"R36S card setup");
    gtk_window_set_deletable(bar,0);
    gtk_message_dialog_format_secondary_text(bar,"%s","Checking the installed game folder...");
    gtk_widget_show_all(bar);pump();
}
static void show_status(int percent){
    gtk_message_dialog_format_secondary_text(bar,"Copying and checking game files    %d%%",percent);
    pump();
}
static void end_status(void){gtk_widget_destroy(bar);pump();}
*/
import "C"
import (
	"os/exec"
	"unsafe"
)

func guiInit() bool { return C.gtk_init_check(nil, nil) != 0 }
func choose() string {
	name := C.pick_game()
	if name == nil {
		return ""
	}
	defer C.g_free(unsafe.Pointer(name))
	return C.GoString(name)
}
func notify(text string, mode int) bool {
	msg := C.CString(text)
	defer C.free(unsafe.Pointer(msg))
	return C.notify_user(msg, C.int(mode)) == -3
}
func begin()                    { C.start_status() }
func update(p int, text string) { C.show_status(C.int(p)) }
func finish()                   { C.end_status() }
func retry(msg string) bool     { return notify(msg, 0) }
func success(path string) {
	if notify("Copy BOTH items from this folder into ports on the games card:\n\n"+path+"\n\nBack up any existing c2r36s folder first. On the console, open Ports > Carmageddon II - R36S.", 1) {
		_ = exec.Command("xdg-open", path).Start()
	}
}
