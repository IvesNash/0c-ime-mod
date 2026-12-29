#!/usr/bin/env python3
"""把改裝套到官方原始碼：python3 apply.py <官方原始碼資料夾>

files/      整個檔案照放（官方不會有這些檔案）。
hooks.toml  插進官方檔案的程式碼。每一處只認一行官方程式（before／after），不比對前後文，
            所以官方搬動函式、改到旁邊的程式時仍然接得上。

任何一處找不到、或找到不只一處，就列出原因並以結束碼 1 結束，一個檔案都不寫。
"""
import os
import sys
import tomllib
from pathlib import Path

HERE = Path(__file__).resolve().parent
KINDS = ("before", "after", "replace", "at")


class Miss(Exception):
    pass


def read(path):
    # Windows 簽出時可能變成 CRLF；一律以 LF 處理與寫出。
    return path.read_bytes().decode("utf-8").replace("\r\n", "\n")


def indent(line):
    return line[: len(line) - len(line.lstrip())]


def scope(lines, start):
    """函式（或型別）的行範圍：定義那一行開頭是 start，結尾是同樣縮排的 }。宣告（先遇到 ;）不算。"""
    found = []
    for i, line in enumerate(lines):
        if not line.startswith(start):
            continue
        text = "\n".join(lines[i : i + 12])
        brace, semi = text.find("{"), text.find(";")
        if brace < 0 or 0 <= semi < brace:
            continue
        end = next((j for j in range(i + 1, len(lines)) if lines[j].startswith(indent(start) + "}")), None)
        if end is not None:
            found.append((i, end))
    if len(found) != 1:
        raise Miss(f"{'找不到' if not found else f'有 {len(found)} 個'}「{start.strip()}」")
    return found[0]


def locate(lines, hook):
    """回傳（行號，刪除行數）：新的程式碼放在這個行號之前。"""
    if hook.get("at") == "end":
        return len(lines), 0
    kind = next(k for k in KINDS if k in hook)
    want = hook[kind]
    lo, hi = scope(lines, hook["in"]) if "in" in hook else (0, len(lines))
    # replace 會拿掉官方的一行，必須整行相同；before／after 只決定位置，行首相同即可（縮排也要相同）。
    hits = [i for i in range(lo, hi) if (lines[i] == want if kind == "replace" else lines[i].startswith(want))]
    if len(hits) != 1:
        where = f"「{hook['in'].strip()}」裡" if "in" in hook else ""
        raise Miss(f"{where}{'找不到' if not hits else f'有 {len(hits)} 行'}「{want.strip()}」")
    return {"before": (hits[0], 0), "after": (hits[0] + 1, 0), "replace": (hits[0], 1)}[kind]


def check(hook):
    kinds = [k for k in KINDS if k in hook]
    unknown = set(hook) - {"name", "file", "in", "add", *KINDS}
    if len(kinds) != 1 or unknown or not all(hook.get(k) for k in ("name", "file", "add", kinds[0])):
        sys.exit(f"hooks.toml 寫錯了：{hook.get('name') or hook}")
    if "at" in hook and hook["at"] != "end":
        sys.exit(f"hooks.toml 寫錯了：{hook['name']} 的 at 只能是 end")


def main():
    if len(sys.argv) != 2 or not (Path(sys.argv[1]) / "go.mod").is_file():
        sys.exit("用法：python3 apply.py <官方原始碼資料夾>")
    src = Path(sys.argv[1])
    hooks = tomllib.loads(read(HERE / "hooks.toml"))["hook"]
    new = sorted(p for p in (HERE / "files").rglob("*") if p.is_file())
    if not hooks or not new:
        sys.exit("hooks.toml 或 files/ 是空的")

    out, misses, edits = {}, [], {}
    for path in new:
        name = path.relative_to(HERE / "files").as_posix()
        if (src / name).exists():
            misses.append(f"{name}：官方已經有同名的檔案")
        out[name] = read(path)
    for hook in hooks:
        check(hook)
        name = hook["file"]
        try:
            if name not in edits:
                if not (src / name).is_file():
                    raise Miss("官方已經沒有這個檔案")
                edits[name] = (read(src / name).split("\n"), [])
            lines, todo = edits[name]
            # 檔案以換行結尾時，最後一個元素是空字串，不算一行。
            body = lines[:-1] if lines[-1] == "" else lines
            todo.append((*locate(body, hook), hook["add"].removesuffix("\n").split("\n")))
        except Miss as e:
            misses.append(f"{name}（{hook['name']}）：{e}")

    if misses:
        print(f"改裝有 {len(misses)} 處接不上，沒有寫入任何檔案：")
        for m in misses:
            print("- " + m)
        if os.environ.get("GITHUB_ACTIONS"):
            text = "\n".join(misses).replace("%", "%25").replace("\n", "%0A")
            print(f"::error title=改裝接不上::{text}")
        sys.exit(1)

    for name, (lines, todo) in edits.items():
        # 從後面往前插，前面的行號才不會跑掉；同一個位置依 hooks.toml 的順序。
        for n, (at, drop, add) in sorted(enumerate(todo), key=lambda t: (t[1][0], t[0]), reverse=True):
            lines[at : at + drop] = add
        out[name] = "\n".join(lines)
    for name, text in out.items():
        path = src / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_bytes(text.encode("utf-8"))
    print(f"改裝已套用：{len(hooks)} 處掛鉤、{len(new)} 個新檔案")


if __name__ == "__main__":
    for stream in (sys.stdout, sys.stderr):
        stream.reconfigure(encoding="utf-8")
    main()
