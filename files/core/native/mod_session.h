// 0c-ime-mod：組字狀態的改裝掛鉤。session.c 開頭引入宣告，檔尾定義 ZC_MOD_SESSION_IMPL 後再引入實作，
// 實作沿用 session.c 的靜態函式。
#ifndef ZC_MOD_SESSION_IMPL

// mixed.c（mod_mixed.h）
bool mod_prefix_word(mixed_context ctx, const char *prefix, size_t n, zc_syllable next, size_t *cut, zc_syllable *prev);
bool mod_two_words(mixed_context ctx, const char *raw, char tone, size_t *at, zc_syllable *done,
                   size_t *cut, zc_syllable *prev);
bool mod_digit_space(mixed_context ctx, const char *lead, char d, zc_syllable next, zc_syllable *prev);
bool mod_literal_reading(mixed_context ctx, const char *keys, zc_syllable *out);

static bool mod_shift_upper(zc_session *s, char k);
static void mod_drive_path(zc_session *s, char k);
static bool mod_two_words_key(zc_session *s, char k);
static bool mod_resolved(zc_session *s, size_t split, zc_syllable y, bool raw, bool retyped, char k);
static bool mod_literal_zhuyin(zc_session *s, size_t pos);
static void mod_more_tone_chars(zc_session *s);
void zc_mod_test_options(zc_options *o);

#else

static bool mod_alnum(char c) {
    return (c>='0' && c<='9') || (c>='A' && c<='Z') || (c>='a' && c<='z');
}

// Shift＋大寫不併入混打：中英混打中按住 Shift 打的大寫字母（A–Z）直接定案為字面，
// 前面待定的按鍵先照原樣定案（iPhone 的 i、macOS 的 mac），放開後的按鍵照正常注音／混打重新起算。
static bool mod_shift_upper(zc_session *s, char k) {
    if (!s->opt.mod_shift_upper || k<'A' || k>'Z') return false;
    size_t n=strlen(s->latin);
    zc_close_menu(s);
    if (*s->accepted) flush_latin(s,false);
    else if (n) {
        insert_ascii(s,s->latin,n,0,false);
        clear_latin(s);
    }
    insert_ascii(s,&k,1,0,false);
    return true;
}

// 磁碟機路徑（C:\Users）：大寫字母已經直接定案，後面的冒號會被當成標點、反斜線變成頓號。
// 按反斜線時若前面正好是單一大寫字母加冒號，把冒號收回待定按鍵，反斜線就照官方接在後面。AE、PS 照舊打得出頓號。
static void mod_drive_path(zc_session *s, char k) {
    size_t at=s->cursor;
    if (k!='\\' || !s->opt.mixed_input || !s->opt.mod_shift_upper || s->english || *s->latin || at<2) return;
    const cell *colon=&s->cells[at-1];
    const char *drive=s->cells[at-2].literal;
    if (colon->explicit_pick || (strcmp(colon->literal,":") && strcmp(colon->literal,"："))) return;
    if (*drive<'A' || *drive>'Z' || drive[1]) return;
    if (at>2 && !s->cells[at-3].literal[1] && mod_alnum(s->cells[at-3].literal[0])) return;
    zc_erase_cell(s,at-1);
    strcpy(s->latin,":");
}

static void mod_keys(cell *c, const char *keys, size_t n, char tone) {
    if (n+2>sizeof(c->keys)) n=sizeof(c->keys)-2;
    memcpy(c->keys,keys,n);
    c->keys[n]=tone;
    c->keys[n+1]=0;
}

// 官方找不到切點時，AE54103（AE製版）、AE-6fu,3（AE而且）切成英文前段＋兩個成詞的音節。
static bool mod_two_words_key(zc_session *s, char k) {
    if (s->choice!=AUTO || *s->accepted) return false;
    size_t at, cut;
    zc_syllable done, prev;
    if (!mod_two_words(mixed_before(s),s->latin,k,&at,&done,&cut,&prev)) return false;
    size_t n=strlen(s->latin);
    insert_ascii(s,s->latin,cut,0,false);
    cell p={.reading=prev};
    mod_keys(&p,s->latin+cut,at-cut-1,s->latin[at-1]);
    finish_reading(s,p);
    cell c={.reading=done};
    mod_keys(&c,s->latin+at,n-at,k);
    finish_reading(s,c);
    clear_latin(s);
    return true;
}

// 游標前 at 格為止的字面文字是不是還在網址、郵件帳號裡（官方 #249）。
static bool mod_domain_at(zc_session *s, size_t at) {
    size_t cursor=s->cursor;
    char first=*s->latin;
    s->cursor=at;
    *s->latin=0;
    bool domain=domain_before(s);
    s->cursor=cursor;
    *s->latin=first;
    return domain;
}

// 英文前段後接單一數字鍵＋空白（AE5␣）剛送進組字區，接著打出的中文與它的一聲讀音成兩字詞時
// （AE5␣fu06 → AE之前、AE0␣5j;␣ → AE安裝）把那兩格換回中文音節。
static void mod_revise_digit_space(zc_session *s, zc_syllable next) {
    size_t at=s->cursor;
    if (at<3) return;
    const cell *sp=&s->cells[at-1], *dg=&s->cells[at-2], *le=&s->cells[at-3];
    if (strcmp(sp->literal," ") || sp->explicit_pick || !sp->tracked) return;
    if (dg->literal[1] || dg->literal[0]<'0' || dg->literal[0]>'9' || dg->explicit_pick) return;
    if (le->literal[1] || !mod_alnum(le->literal[0]) || (le->literal[0]>='0' && le->literal[0]<='9')) return;
    if (mod_domain_at(s,at-1)) return;
    size_t start=at-3;
    while (start && at-2-start<64 && !s->cells[start-1].literal[1] && mod_alnum(s->cells[start-1].literal[0])) --start;
    char lead[65];
    size_t n=0;
    for (size_t i=start; i<at-2; ++i) lead[n++]=s->cells[i].literal[0];
    lead[n]=0;
    char d=dg->literal[0];
    zc_syllable prev;
    if (!mod_digit_space(mixed_before(s),lead,d,next,&prev)) return;
    zc_erase_cell(s,at-1);
    zc_erase_cell(s,at-2);
    cell c={.reading=prev,.keys={d,' '}};
    finish_reading(s,c);
}

// 混打按聲調鍵已解出音節時：
//  1. 官方切出 prefix＋音節，prefix 尾端的數字／標點注音能和這個音節成詞（AE54yji4 → AE製作），拆成三段。
//  2. 沒有切點時，檢查前面剛送出的 AE5␣ 能不能跟這個音節成詞。
static bool mod_resolved(zc_session *s, size_t split, zc_syllable y, bool raw, bool retyped, char k) {
    if (raw || retyped || s->choice!=AUTO || *s->accepted) return false;
    if (!split) {
        mod_revise_digit_space(s,y);
        return false;
    }
    size_t cut;
    zc_syllable prev;
    if (!mod_prefix_word(mixed_before(s),s->latin,split,y,&cut,&prev)) return false;
    size_t n=strlen(s->latin);
    insert_ascii(s,s->latin,cut,0,false);
    cell p={.reading=prev};
    mod_keys(&p,s->latin+cut,split-cut-1,s->latin[split-1]);
    finish_reading(s,p);
    cell c={.reading=y};
    mod_keys(&c,s->latin+split,n-split,k);
    finish_reading(s,c);
    clear_latin(s);
    return true;
}

// 已送進組字區的字面數字（AE54的 的 54、AE5␣打 的 5␣）上按 ↓：英文字母後面、能組成注音音節的字面按鍵
// 換成帶原按鍵的音節，再照一般音節列候選（第二項以後有原按鍵可選回）。純數字或後面還接數字的不觸發。
static bool mod_literal_zhuyin(zc_session *s, size_t pos) {
    if (!s->opt.mixed_input || s->english || pos>=s->n) return false;
    const char *here=s->cells[pos].literal;
    if (!*here || here[1]) return false;
    mixed_context ctx={.d=s->d,.layout=s->opt.layout,.english=english_view(s),.left=s->trial,.n=0};
    for (size_t len=3; len>=2; --len) {
        for (size_t start=pos+1>len ? pos+1-len : 1; start<=pos; ++start) {
            size_t end=start+len;
            if (!start || end>s->n) continue;
            const char *prev=s->cells[start-1].literal;
            if (prev[1] || !((*prev|32)>='a' && (*prev|32)<='z')) continue;
            if (end<s->n && !s->cells[end].literal[1] && s->cells[end].literal[0]>='0' && s->cells[end].literal[0]<='9') continue;
            char keys[5];
            bool valid=true;
            for (size_t i=start; i<end && valid; ++i) {
                const cell *c=&s->cells[i];
                valid=c->literal[0] && !c->literal[1] && (unsigned char)c->literal[0]<128;
                keys[i-start]=c->literal[0];
            }
            keys[len]=0;
            zc_syllable y;
            if (!valid || !mod_literal_reading(ctx,keys,&y)) continue;
            for (size_t i=end; i>start; --i) zc_erase_cell(s,i-1);
            s->cursor=start;
            cell c={.reading=y};
            strcpy(c.keys,keys);
            zc_insert_cell(s,c);
            s->cursor=s->opt.candidate_before_cursor ? start+1 : start;
            s->dirty=true;
            return refresh(s);
        }
    }
    return false;
}

// 待定的 AE54 按 ↓ 時，官方只列前五個同音字；改裝的「大寫英數＋單一注音鍵」補列其餘的字（含排第 7 的「製」）。
static void mod_more_tone_chars(zc_session *s) {
    size_t at=s->tone_at, n=strlen(s->latin);
    if (!at || n!=at+2 || s->latin[at-1]<'A' || s->latin[at-1]>'Z') return;
    zc_candidates list;
    if (zc_candidates_in_context(s->d,&s->tone_candidate,1,NULL,s->d->tuning.beam,0,1,&list)!=ZC_DECODE_OK) return;
    zc_pin_candidates(s->d,list.count,get(s->model,PICKED,s->tone_candidate.text),s->tone_candidate.text);
    char word[sizeof(s->latin)+4];
    memcpy(word,s->latin,at);
    for (size_t i=5; i<list.count; ++i) {
        zc_entry e=list.items[i].entry;
        if (e.bytes>4) continue;
        memcpy(word+at,e.surface,e.bytes);
        word[at+e.bytes]=0;
        if (!offer_mixed(s,word)) return;
    }
}

// 測試驅動程式（internal/nativecheck/testdata/ipc.c）依 ZC_MOD_TEST 開啟改裝選項；正式服務不呼叫。
void zc_mod_test_options(zc_options *o) {
    const char *v=getenv("ZC_MOD_TEST");
    if (!v) return;
    o->mod_end_on_toggle=strstr(v,"toggle")!=NULL;
    o->mod_shift_upper=strstr(v,"upper")!=NULL;
}

#endif
