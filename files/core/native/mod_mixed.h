// 0c-ime-mod：中英混打的英文後接注音補救。由 mixed.c 結尾引入，沿用 mixed.c 的靜態函式。
//
//  1. 單一個大寫字母後面接注音一聲（Pz/␣ → P風）；接聲調鍵由官方 #120 處理。
//  2. 「我的詞彙」裡的英文詞當英文前段（加了 AE 後 AE54 → AE至、AE5␣ → AE之）。
//  3. 全大寫後快打反序兩鍵（HTMLk27 → HTML的、MACkx7 → MAC了）。
//  4. 英文後面緊接數字／標點鍵組成的注音，後面接中文且兩音節在詞庫成詞時切回中文
//     （AE54yji4 → AE製作、AE54103 → AE製版、AE5␣fu06 → AE之前）；單獨打時照官方維持型號。
//  5. 待定的大寫英數＋單一非字母注音鍵＋聲調（AE54）按 ↓ 列出該讀音的中文字。
//
// 以上都依標準（大千）排列的數字鍵設計，只在標準排列作用；倚天 41 鍵的混打（官方 #158）照官方判斷。

static bool mod_layout(mixed_context ctx) { return ctx.layout==ZC_STANDARD; }

static bool mod_custom_english(mixed_context ctx, const char *s) {
    return ctx.english.personal && ctx.english.personal->custom &&
           zc_custom_english(ctx.english.personal->custom,s,false);
}

static bool mod_learned_english(mixed_context ctx, const char *s) {
    zc_english_info e;
    return zc_english_lookup(ctx.english.personal,s,&e) && e.known && !strcmp(e.text,s);
}

static bool mod_tone_ok(char tone, zc_syllable y) {
    return tone!='7' || strstr(y.text,"˙");
}

// 有效的英文／英數前段：以字母結尾、只含英數，而且含大寫字母或是兩個以上的小寫字母（排除 p54cl3 的 p）。
static bool mod_word_lead(const char *lead, size_t n) {
    if (!n || !letter(lead[n-1])) return false;
    bool caps=false, all_letters=true;
    for (size_t i=0; i<n; ++i) {
        if (upper(lead[i])) caps=true;
        else if (lead[i]>='a' && lead[i]<='z') continue;
        else if (digit(lead[i])) all_letters=false;
        else return false;
    }
    return caps || (n>=2 && all_letters);
}

static bool mod_pair(mixed_context ctx, zc_syllable a, zc_syllable b, bool prefix) {
    zc_syllable ys[2]={a,b};
    zc_range r=zc_system_find(ctx.d->lex,ys,2,prefix);
    if (r.begin!=r.end) return true;
    matches it=zc_matches(ctx.d,ys,2);
    zc_entry e;
    return zc_next_phrase(ctx.d,&it,prefix,&e);
}

// 官方 boundary 找不到切點後的改裝切點。
static bool mod_boundary(mixed_context ctx, const char *raw, char tone, size_t *split, zc_syllable *out) {
    if (!mod_layout(ctx)) return false;
    size_t n=strlen(raw);
    zc_syllable y;
    // 「我的詞彙」裡的英文詞比照已知英文詞切開後面的注音。
    for (size_t at=n-1; at>=2 && at<n; --at) {
        char prefix[65];
        memcpy(prefix,raw,at);
        prefix[at]=0;
        const char *rest=raw+at;
        if (!mod_custom_english(ctx,prefix) || !ordered(ctx.layout,rest)) continue;
        if (tone==' ' && !strpbrk(rest,"abcdefghijklmnopqrstuvwxyz0123456789")) continue;
        if (!reading(ctx,rest,tone,&y) || !mod_tone_ok(tone,y)) continue;
        if (tone==' ') {
            matches it=zc_matches(ctx.d,&y,1);
            zc_entry e;
            if (!zc_next(ctx.d,&it,&e) || !common(ctx,y,1.5e-6)) continue;
        } else if (!letters(rest) && rare(ctx,y)) continue;
        *split=at;
        *out=y;
        return true;
    }
    // 單一大寫字母之後的一聲（Pz/␣ → P風）。Pig␣、Ted␣ 是英文字。
    if (tone==' ' && n>=3 && upper(raw[0]) && raw[1]>='a' && raw[1]<='z') {
        bool plain=true;
        for (const char *p=raw+1; *p; ++p) if (upper(*p) || (unsigned char)*p>0x7f) plain=false;
        if (plain && ordered(ctx.layout,raw+1) && !word(ctx,raw) && reading(ctx,raw+1,tone,&y) && score(ctx,y)>=1e-4) {
            *split=1;
            *out=y;
            return true;
        }
    }
    // 兩個以上全大寫字母後面快打反序兩鍵接聲調組成常用字。
    if (tone!=' ' && n>=4) {
        size_t up=0;
        for (size_t i=0; i<n; ++i) if (upper(raw[i])) up=i+1;
        bool caps=up>=2 && n-up==2;
        for (size_t i=0; caps && i<up; ++i) caps=upper(raw[i]);
        if (caps && raw[up]>='a' && raw[up]<='z' && !ordered(ctx.layout,raw+up) &&
            reading(ctx,raw+up,tone,&y) && mod_tone_ok(tone,y) && common(ctx,y,1e-4)) {
            *split=up;
            *out=y;
            return true;
        }
    }
    return false;
}

// prefix（含結尾聲調鍵，例如 AE54）尾端的數字／標點注音能和 next 在詞庫組成詞（製作）時，
// 拆成英文前段 prefix[:cut]（AE）＋ prev（ㄓˋ，按鍵 prefix[cut:]）。網址、郵件帳號裡的數字照官方 #249 保留原文。
bool mod_prefix_word(mixed_context ctx, const char *prefix, size_t n, zc_syllable next, size_t *cut, zc_syllable *prev) {
    if (!mod_layout(ctx) || ctx.domain_before || n<3 || n>64 || !strchr("3467",prefix[n-1])) return false;
    char word_[65];
    memcpy(word_,prefix,n);
    word_[n]=0;
    if (token(word_)!=UNKNOWN || mod_custom_english(ctx,word_) || mod_learned_english(ctx,word_)) return false;
    char tone=prefix[n-1];
    for (size_t c=n>4 ? n-3 : 1; c+2<=n; ++c) {
        if (!mod_word_lead(prefix,c)) continue;
        char body[65];
        memcpy(body,prefix+c,n-1-c);
        body[n-1-c]=0;
        if (letters(body) || !ordered(ctx.layout,body)) continue;
        bool known=false;
        for (size_t i=c+1; i<=n && !known; ++i) {
            char head[65];
            memcpy(head,prefix,i);
            head[i]=0;
            known=token(head)!=UNKNOWN;
        }
        if (known) continue;
        zc_syllable y;
        if (!reading(ctx,body,tone,&y) || !mod_tone_ok(tone,y) || !common(ctx,y,1.5e-6)) continue;
        if (mod_pair(ctx,y,next,true)) {
            *cut=c;
            *prev=y;
            return true;
        }
    }
    return false;
}

// 官方找不到切點時（AE54103、AE-6fu,3），試著切成英文前段＋prev＋done 且 prev＋done 成詞。
bool mod_two_words(mixed_context ctx, const char *raw, char tone, size_t *at, zc_syllable *done,
                   size_t *cut, zc_syllable *prev) {
    size_t n=strlen(raw);
    if (n<4) return false;
    for (size_t i=n-1; i>=3; --i) {
        const char *rest=raw+i;
        if (tone==' ' && n-i<2) continue;
        zc_syllable y;
        if (!ordered(ctx.layout,rest) || !reading(ctx,rest,tone,&y) || !mod_tone_ok(tone,y) || !common(ctx,y,1.5e-6)) continue;
        if (mod_prefix_word(ctx,raw,i,y,cut,prev)) {
            *at=i;
            *done=y;
            return true;
        }
    }
    return false;
}

// 英文前段後接單一數字鍵＋空白（AE5␣）已送出，緊接著的中文與它的一聲讀音在詞庫成兩字詞時改回中文音節。
bool mod_digit_space(mixed_context ctx, const char *lead, char d, zc_syllable next, zc_syllable *prev) {
    size_t n=strlen(lead);
    if (!mod_layout(ctx) || !mod_word_lead(lead,n) || n>62) return false;
    char tok[65];
    memcpy(tok,lead,n);
    tok[n]=d;
    tok[n+1]=0;
    if (token(tok)!=UNKNOWN || mod_custom_english(ctx,tok) || mod_learned_english(ctx,tok)) return false;
    char body[2]={d,0};
    zc_syllable y;
    if (!reading(ctx,body,' ',&y) || strpbrk(y.text,"ˊˇˋ˙") || !strcmp(y.text,next.text)) return false;
    if (!common(ctx,y,1.5e-6) || !mod_pair(ctx,y,next,false)) return false;
    *prev=y;
    return true;
}

// 待定按鍵是「大寫英數＋單一非字母注音鍵＋聲調」（AE54）時，↓ 列出該讀音的中文字；小寫開頭（kevin87）不觸發。
static bool mod_tone_candidate(mixed_context ctx, const char *raw, size_t *split, zc_syllable *out) {
    size_t n=strlen(raw);
    if (!mod_layout(ctx) || n<3 || n>64 || !strchr("3467",raw[n-1])) return false;
    char tone=raw[n-1];
    size_t at=n-2;
    if (!upper(raw[at-1]) || letter(raw[at])) return false;
    for (size_t i=0; i<at; ++i) if (!letter(raw[i]) && !digit(raw[i])) return false;
    char body[2]={raw[at],0};
    zc_syllable y;
    if (!reading(ctx,body,tone,&y) || !mod_tone_ok(tone,y) || !common(ctx,y,1.5e-6)) return false;
    *split=at;
    *out=y;
    return true;
}

// 已送進組字區的字面按鍵（AE54的 的 54、AE5␣打 的 5␣）若是一個注音音節，回傳讀音；需有單字。
bool mod_literal_reading(mixed_context ctx, const char *keys, zc_syllable *out) {
    size_t n=strlen(keys);
    if (!mod_layout(ctx) || n<2 || n>4 || !strchr(" 6347",keys[n-1])) return false;
    char tone=keys[n-1], body[4];
    memcpy(body,keys,n-1);
    body[n-1]=0;
    if (letters(body) || !ordered(ctx.layout,body)) return false;
    if (tone==' ' && !strpbrk(body,"0123456789")) return false;
    if (!reading(ctx,body,tone,out) || !mod_tone_ok(tone,*out)) return false;
    matches it=zc_matches(ctx.d,out,1);
    zc_entry e;
    return zc_next(ctx.d,&it,&e);
}
