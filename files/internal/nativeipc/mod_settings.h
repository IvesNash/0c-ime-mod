// 0c-ime-mod：改裝設定。由 settings.c 引入，沿用它的 flag()。設定檔欄位與 internal/settings/mod.go 相同，
// 官方版讀到這些鍵會原樣保留。english_apps 交給 Windows 外殼（info 的 english_apps，以 | 分隔執行檔名稱）。

static char mod_english_apps[64*129];
static bool mod_end_on_toggle=true, mod_shift_upper=true;

static bool mod_app_char_ok(char c) {
    return (unsigned char)c>=0x20 && !strchr("|\"<>:*?\\/",c);
}

static void mod_settings(json *obj, zc_options *o) {
    mod_end_on_toggle=flag(obj,"end_composition_on_toggle",true);
    mod_shift_upper=flag(obj,"shift_upper_literal",true);
    o->mod_end_on_toggle=mod_end_on_toggle;
    o->mod_shift_upper=mod_shift_upper;
    size_t used=0, count=0;
    mod_english_apps[0]=0;
    json *list=yyjson_obj_get(obj,"english_apps");
    size_t index, max;
    json *item;
    yyjson_arr_foreach(list,index,max,item) {
        const char *name=yyjson_get_str(item);
        if (!name || count==64) continue;
        size_t n=strlen(name);
        bool ok=n && n<=128;
        for (size_t i=0; ok && i<n; ++i) ok=mod_app_char_ok(name[i]);
        if (!ok || used+n+2>sizeof(mod_english_apps)) continue;
        if (used) mod_english_apps[used++]='|';
        memcpy(mod_english_apps+used,name,n);
        used+=n;
        mod_english_apps[used]=0;
        ++count;
    }
}

static bool mod_settings_info(zc_ipc_info *out) {
    return zc_ipc_info_set(out,"end_composition_on_toggle",mod_end_on_toggle ? "true" : "false") &&
        zc_ipc_info_set(out,"shift_upper_literal",mod_shift_upper ? "true" : "false") &&
        zc_ipc_info_set(out,"english_apps",mod_english_apps);
}
