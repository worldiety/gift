// imebuffer_test.cpp - tests ImeBuffer, the UTF-16 text buffer GiftView keeps
// for the input method. Built and run by sailfish/scripts/build-rpm.sh in the
// Sailfish OS build environment, with Qt 5's QtCore only:
//   g++ -std=c++14 -fPIC -I/usr/include/qt5 -I/usr/include/qt5/QtCore imebuffer_test.cpp ../imebuffer.cpp -lQt5Core
#include "../imebuffer.h"

#include <cstdio>

static int failures;

static void check(const char *name, const ImeState &got, const QString &text, int s, int e, int cs, int ce) {
    ImeState want;
    want.text = text;
    want.selectionStart = s;
    want.selectionEnd = e;
    want.composingStart = cs;
    want.composingEnd = ce;
    if (got != want) {
        failures++;
        std::printf("FAIL %s: got \"%s\" sel %d..%d comp %d..%d, want \"%s\" sel %d..%d comp %d..%d\n", name,
                    got.text.toUtf8().constData(), got.selectionStart, got.selectionEnd, got.composingStart,
                    got.composingEnd, text.toUtf8().constData(), s, e, cs, ce);
    } else {
        std::printf("ok   %s\n", name);
    }
}

int main() {
    const ImeBuffer::Selection none;
    const QString emoji = QString::fromUtf8("\xF0\x9F\x98\x80"); // U+1F600, two UTF-16 units

    {
        ImeBuffer b;
        b.seed("", 0, 0);
        b.apply("", 0, 0, "Sail", -1, none);
        check("preedit on empty", b.state(), "Sail", 4, 4, 0, 4);
        b.apply("Sailfish", 0, 0, "", -1, none);
        check("commit replaces preedit", b.state(), "Sailfish", 8, 8, -1, -1);
        if (b.text() != "Sailfish" || b.cursor() != 8) { failures++; std::printf("FAIL surrounding text\n"); }
    }
    {
        ImeBuffer b;
        b.seed("Hello world", 5, 5);
        b.apply("", 0, 0, "ab", 1, none);
        check("preedit in the middle, cursor inside", b.state(), "Helloab world", 6, 6, 5, 7);
        if (b.text() != "Hello world") { failures++; std::printf("FAIL preedit leaked into surrounding text\n"); }
    }
    {
        // Maliit's word correction: replace "teh" before the cursor.
        ImeBuffer b;
        b.seed("say teh", 7, 7);
        b.apply("the ", -3, 3, "", -1, none);
        check("replacement before cursor", b.state(), "say the ", 8, 8, -1, -1);
    }
    {
        ImeBuffer b;
        b.seed("abcdef", 1, 4); // "bcd" selected
        b.apply("X", 0, 0, "", -1, none);
        check("commit replaces selection", b.state(), "aXef", 2, 2, -1, -1);
    }
    {
        ImeBuffer b;
        b.seed("abcdef", 4, 1); // reversed selection
        check("reversed selection reported ordered", b.state(), "abcdef", 1, 4, -1, -1);
        b.backspace();
        check("backspace deletes selection", b.state(), "aef", 1, 1, -1, -1);
    }
    {
        ImeBuffer b;
        b.seed("a" + emoji, 3, 3);
        b.backspace();
        check("backspace removes a surrogate pair", b.state(), "a", 1, 1, -1, -1);
        b.backspace();
        b.backspace();
        check("backspace at start", b.state(), "", 0, 0, -1, -1);
    }
    {
        ImeBuffer b;
        b.seed(emoji + "b", 1, 1); // inside the pair: moved before it
        check("seed off a surrogate pair", b.state(), emoji + "b", 0, 0, -1, -1);
        b.moveCursor(+1);
        check("move right over a pair", b.state(), emoji + "b", 2, 2, -1, -1);
        b.deleteForward();
        check("delete forward", b.state(), emoji, 2, 2, -1, -1);
    }
    {
        ImeBuffer b;
        b.seed("x", 1, 1);
        b.apply(emoji, 0, 0, "", -1, none);
        check("commit an emoji", b.state(), "x" + emoji, 3, 3, -1, -1);
    }
    {
        ImeBuffer b;
        b.seed("hello", 5, 5);
        ImeBuffer::Selection sel;
        sel.present = true;
        sel.start = 1;
        sel.length = 3;
        b.apply("", 0, 0, "", -1, sel);
        check("selection attribute", b.state(), "hello", 1, 4, -1, -1);
    }
    {
        ImeBuffer b;
        b.seed("ab", 2, 2);
        b.insert("\n");
        check("insert a line break", b.state(), "ab\n", 3, 3, -1, -1);
    }
    {
        ImeBuffer b;
        b.seed("ab", 2, 2);
        b.apply("", 0, 0, "c", -1, none);
        b.backspace();
        check("backspace while composing drops the preedit", b.state(), "ab", 2, 2, -1, -1);
    }
    {
        // U+0000 is text: it survives the UTF-8 round trip with explicit
        // lengths that gift_host.h prescribes, and editing after it.
        const QString seed = QString("ab") + QChar(0) + QString("cd");
        const QByteArray utf8 = seed.toUtf8();
        const QString back = QString::fromUtf8(utf8.constData(), utf8.size());
        ImeBuffer b;
        b.seed(back, 5, 5);
        b.apply("x", 0, 0, "", -1, none);
        check("NUL in the text", b.state(), seed + "x", 6, 6, -1, -1);
        if (b.state().text.toUtf8().size() != 6) { failures++; std::printf("FAIL NUL: UTF-8 length\n"); }
    }

    // Reseeds (classifyReseed): what GiftView::startTextInput keeps.
    {
        // Predictive typing: the input method committed "hello " and the
        // next letter "w" is its preedit when the program, which applied the
        // commit, reseeds with the field: "hello ", caret 6. The preedit
        // stays (and with it the input method's word), so the next letter
        // makes "wo" and not "o".
        ImeBuffer b;
        b.seed("", 0, 0);
        b.apply("", 0, 0, "hello", -1, none);
        b.apply("hello ", 0, 0, "", -1, none);
        b.apply("", 0, 0, "w", -1, none);
        const ImeState reported = b.state();
        check("preedit after a commit", reported, "hello w", 7, 7, 6, 7);
        const Reseed r = classifyReseed(b, reported, "hello ", 6, 6);
        if (r != Reseed::KeepPreedit) { failures++; std::printf("FAIL reseed after a commit keeps the preedit\n"); }
        else std::printf("ok   reseed after a commit keeps the preedit\n");
        b.apply("", 0, 0, "wo", -1, none);
        check("the word goes on", b.state(), "hello wo", 8, 8, 6, 8);
    }
    {
        ImeBuffer b;
        b.seed("abc", 3, 3);
        b.apply("d", 0, 0, "", -1, none);
        const ImeState reported = b.state();
        if (classifyReseed(b, reported, "abcd", 4, 4) != Reseed::Unchanged) {
            failures++;
            std::printf("FAIL reseed with the reported state is unchanged\n");
        } else {
            std::printf("ok   reseed with the reported state is unchanged\n");
        }
        // A stale seed (the program has not seen the latest edit yet) and a
        // moved caret both replace the buffer.
        if (classifyReseed(b, reported, "abc", 3, 3) != Reseed::Replace ||
            classifyReseed(b, reported, "abcd", 2, 2) != Reseed::Replace) {
            failures++;
            std::printf("FAIL changed seeds replace\n");
        } else {
            std::printf("ok   changed seeds replace\n");
        }
    }
    {
        // With a preedit, only the committed text at the cursor keeps it.
        ImeBuffer b;
        b.seed("ab", 2, 2);
        b.apply("", 0, 0, "c", -1, none);
        const ImeState reported = b.state();
        if (classifyReseed(b, reported, "ab", 1, 1) != Reseed::Replace ||
            classifyReseed(b, reported, "abx", 2, 2) != Reseed::Replace ||
            classifyReseed(b, reported, "ab", 0, 2) != Reseed::Replace) {
            failures++;
            std::printf("FAIL a preedit survives only its own seed\n");
        } else {
            std::printf("ok   a preedit survives only its own seed\n");
        }
    }
    std::printf("%s\n", failures ? "FAILED" : "PASS");
    return failures ? 1 : 0;
}
