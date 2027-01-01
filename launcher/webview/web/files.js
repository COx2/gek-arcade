// The files of a game. Go's own wasm_exec.js has none, so games couldn't keep their scores.
// They are in memory while the game runs. changed(path, data) is called for each file that was written, and with null for each
// one that was removed. print(text) gets what the game writes to its standard output and error.
"use strict";

function makeFiles(start, changed, print) {
    const constants = {
        O_RDONLY: 0, O_WRONLY: 1, O_RDWR: 2, O_CREAT: 0o100, O_EXCL: 0o200, O_TRUNC: 0o1000, O_APPEND: 0o2000, O_DIRECTORY: 0o200000,
    };
    const files = new Map(); // path -> {data, time}
    const folders = new Set(["/", "/tmp"]);
    const opened = new Map(); // number -> {path, file, at, flags, dirty}
    let next = 3; // 0 to 2 are the standard input, output and error
    const decoder = new TextDecoder();

    const fail = code => { throw Object.assign(new Error(code), { code }); };
    const clean = path => "/" + path.split("/").filter(p => p && p !== ".").join("/");
    const parent = path => path.slice(0, path.lastIndexOf("/")) || "/";
    const addFolder = path => {
        for (; !folders.has(path); path = parent(path)) folders.add(path);
    };
    const get = number => opened.get(number) ?? fail("EBADF");
    const resize = (file, length) => {
        const data = new Uint8Array(length);
        data.set(file.data.subarray(0, length));
        file.data = data;
        file.time = Date.now();
    };
    const save = f => {
        if (f.dirty && files.get(f.path) === f.file) changed(f.path, f.file.data);
        f.dirty = false;
    };
    const stat = path => {
        const file = files.get(path);
        if (!file && !folders.has(path)) fail("ENOENT");
        const size = file ? file.data.length : 0, time = file ? file.time : 0;
        return {
            dev: 0, ino: 0, mode: file ? 0o100644 : 0o040755, nlink: 1, uid: 0, gid: 0, rdev: 0, size, blksize: 4096,
            blocks: Math.ceil(size / 512), atimeMs: time, mtimeMs: time, ctimeMs: time, isDirectory: () => !file,
        };
    };
    const children = path => {
        const inside = path === "/" ? "/" : path + "/";
        return [...folders, ...files.keys()].filter(p => p !== "/" && p.startsWith(inside) && !p.slice(inside.length).includes("/"))
            .map(p => p.slice(inside.length));
    };

    const calls = {
        open(path, flags) {
            path = clean(path);
            let file = files.get(path);
            if (folders.has(path)) {
                if (flags & (constants.O_WRONLY | constants.O_RDWR)) fail("EISDIR");
            } else if (flags & constants.O_DIRECTORY) {
                fail(file ? "ENOTDIR" : "ENOENT");
            } else if (!file) {
                if (!(flags & constants.O_CREAT) || !folders.has(parent(path))) fail("ENOENT");
                file = { data: new Uint8Array(0), time: Date.now() };
                files.set(path, file);
            } else if (flags & constants.O_CREAT && flags & constants.O_EXCL) {
                fail("EEXIST");
            } else if (flags & constants.O_TRUNC) {
                resize(file, 0);
            }
            opened.set(next, { path, file, flags, at: 0, dirty: !!(flags & (constants.O_CREAT | constants.O_TRUNC)) });
            return next++;
        },
        close(number) {
            save(get(number));
            opened.delete(number);
        },
        read(number, buffer, offset, length, position) {
            if (number === 0) return 0;
            const f = get(number);
            if (!f.file) fail("EISDIR");
            const from = position ?? f.at;
            const part = f.file.data.subarray(from, from + length);
            buffer.set(part, offset);
            if (position === null) f.at += part.length;
            return part.length;
        },
        write(number, buffer, offset, length, position) {
            const part = buffer.subarray(offset, offset + length);
            if (number === 1 || number === 2) {
                print(decoder.decode(part));
                return length;
            }
            const f = get(number);
            if (!f.file || !(f.flags & (constants.O_WRONLY | constants.O_RDWR))) fail("EBADF");
            const from = f.flags & constants.O_APPEND ? f.file.data.length : position ?? f.at;
            resize(f.file, Math.max(f.file.data.length, from + length));
            f.file.data.set(part, from);
            if (position === null) f.at = from + length;
            f.dirty = true;
            return length;
        },
        fsync(number) { save(get(number)); },
        ftruncate(number, length) {
            const f = get(number);
            resize(f.file ?? fail("EISDIR"), length);
            f.dirty = true;
        },
        truncate(path, length) {
            path = clean(path);
            const file = files.get(path) ?? fail("ENOENT");
            resize(file, length);
            changed(path, file.data);
        },
        stat: path => stat(clean(path)),
        lstat: path => stat(clean(path)),
        fstat: number => stat(get(number).path),
        mkdir(path) {
            path = clean(path);
            if (folders.has(path) || files.has(path)) fail("EEXIST");
            if (!folders.has(parent(path))) fail("ENOENT");
            folders.add(path);
        },
        readdir(path) {
            path = clean(path);
            if (!folders.has(path)) fail("ENOENT");
            return children(path);
        },
        rmdir(path) {
            path = clean(path);
            if (!folders.has(path)) fail("ENOENT");
            if (children(path).length > 0) fail("ENOTEMPTY");
            folders.delete(path);
        },
        unlink(path) {
            path = clean(path);
            if (!files.delete(path)) fail("ENOENT");
            changed(path, null);
        },
        rename(from, to) {
            [from, to] = [clean(from), clean(to)];
            const file = files.get(from) ?? fail(folders.has(from) ? "ENOSYS" : "ENOENT");
            if (folders.has(to) || !folders.has(parent(to))) fail(folders.has(to) ? "EISDIR" : "ENOENT");
            if (from === to) return;
            files.delete(from);
            files.set(to, file);
            changed(to, file.data);
            changed(from, null);
        },
        chmod() { },
        fchmod() { },
        utimes() { },
    };
    for (const name of ["chown", "fchown", "lchown", "link", "symlink", "readlink"]) calls[name] = () => fail("ENOSYS");

    for (const [path, data] of start) {
        addFolder(parent(clean(path)));
        files.set(clean(path), { data, time: Date.now() });
    }
    // Go passes a function for the result as the last argument
    const fs = { constants, writeSync: (number, buffer) => calls.write(number, buffer, 0, buffer.length, null) };
    for (const [name, call] of Object.entries(calls)) {
        fs[name] = (...args) => {
            const done = args.pop();
            let result;
            try {
                result = call(...args);
            } catch (e) {
                done(e.code ? e : Object.assign(e, { code: "EIO" }));
                return;
            }
            done(null, result);
        };
    }
    return fs;
}
