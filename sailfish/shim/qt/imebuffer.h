/*
 * imebuffer.h - the text buffer a GiftView keeps for the input method.
 *
 * The program seeds it with gift_host_start_text_input; the input method
 * (Maliit on Sailfish OS) edits it through QInputMethodEvent; the view
 * reports every change back through text_input_state. Everything is in
 * UTF-16 code units, which is what QString and gift_host.h count in.
 *
 * Two views of the same buffer exist:
 *   - the committed text with cursor and anchor, which Qt's input method
 *     queries see (ImSurroundingText, ImCursorPosition, ImAnchorPosition);
 *     the preedit is not part of it, as in every Qt text editor;
 *   - the reported state, which the program sees: the preedit inserted at
 *     the cursor and marked as the composing range, the way Android's
 *     Editable carries a composing span.
 *
 * Copyright the gift authors. BSD-2-Clause.
 */
#ifndef GIFT_IMEBUFFER_H
#define GIFT_IMEBUFFER_H

#include <QString>

struct ImeState {
    QString text;
    int selectionStart = 0;
    int selectionEnd = 0;
    int composingStart = -1; // -1, -1: nothing is being composed
    int composingEnd = -1;

    bool operator==(const ImeState &o) const {
        return text == o.text && selectionStart == o.selectionStart && selectionEnd == o.selectionEnd &&
               composingStart == o.composingStart && composingEnd == o.composingEnd;
    }
    bool operator!=(const ImeState &o) const { return !(*this == o); }
};

class ImeBuffer {
public:
    // Replaces the content and drops the preedit. The selection is clamped
    // to the text and moved off the middle of surrogate pairs.
    void seed(const QString &text, int selectionStart, int selectionEnd);
    void clear() { seed(QString(), 0, 0); }

    // Applies a QInputMethodEvent, with the semantics of Qt's own line edit
    // (QWidgetLineControl::processInputMethodEvent): the selection goes when
    // anything is input, replacementStart is relative to the cursor and
    // replacementLength counts from there, the commit string is inserted at
    // the cursor, a Selection attribute (absolute positions in the committed
    // text) moves cursor and anchor, and the preedit sits at the cursor.
    // preeditCursor is the cursor inside the preedit, -1 for its end.
    struct Selection {
        bool present = false;
        int start = 0;
        int length = 0;
    };
    void apply(const QString &commit, int replacementStart, int replacementLength, const QString &preedit,
               int preeditCursor, const Selection &selection);

    // Editing keys. Each returns whether the buffer changed.
    bool backspace();     // the selection, or the code point before the cursor
    bool deleteForward(); // the selection, or the code point after the cursor
    bool moveCursor(int direction); // -1 left, +1 right, by code point
    bool moveCursorTo(int position); // Home/End
    void insert(const QString &s);   // replaces the selection, drops the preedit

    // What the program is told.
    ImeState state() const;

    // What Qt's input method queries are told.
    const QString &text() const { return m_text; }
    int cursor() const { return m_cursor; }
    int anchor() const { return m_anchor; }
    QString selectedText() const;
    const QString &preedit() const { return m_preedit; }
    bool hasSelection() const { return m_cursor != m_anchor; }

private:
    bool removeSelection();
    int clamp(int pos) const;
    int prevBoundary(int pos) const;
    int nextBoundary(int pos) const;

    QString m_text;
    int m_cursor = 0;
    int m_anchor = 0;
    QString m_preedit;
    int m_preeditCursor = -1;
};

// How a view takes a reseed: gift_host_start_text_input while its session is
// on. The program reseeds after every state it receives, with the text of its
// field, which never holds the preedit.
enum class Reseed {
    // The seed is what the view last reported: nothing changes.
    Unchanged,
    // The seed is the buffer's committed text and caret, and the buffer holds
    // a preedit: the input method's word in progress, which the program has
    // shown as a composition but not yet seen in a state of the new
    // generation. The buffer and the input method keep it; the view reports
    // the buffer again under the new generation.
    KeepPreedit,
    // The content changed: the view seeds the buffer and resets the input
    // method.
    Replace,
};

// classifyReseed decides how a view whose buffer is buf and whose last
// reported state is lastReported takes the seed text with the selection
// selectionStart..selectionEnd.
Reseed classifyReseed(const ImeBuffer &buf, const ImeState &lastReported, const QString &text, int selectionStart,
                      int selectionEnd);

#endif // GIFT_IMEBUFFER_H
