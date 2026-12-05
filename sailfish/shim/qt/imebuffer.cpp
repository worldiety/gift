/*
 * imebuffer.cpp - see imebuffer.h.
 *
 * Copyright the gift authors. BSD-2-Clause.
 */
#include "imebuffer.h"

#include <QtGlobal>

// clamp bounds pos to the text and moves it off the low half of a surrogate
// pair, so that no edit ever splits a code point.
int ImeBuffer::clamp(int pos) const {
    pos = qBound(0, pos, m_text.size());
    if (pos > 0 && pos < m_text.size() && m_text.at(pos).isLowSurrogate() && m_text.at(pos - 1).isHighSurrogate())
        pos--;
    return pos;
}

int ImeBuffer::prevBoundary(int pos) const {
    if (pos <= 0) return 0;
    if (pos >= 2 && m_text.at(pos - 1).isLowSurrogate() && m_text.at(pos - 2).isHighSurrogate()) return pos - 2;
    return pos - 1;
}

int ImeBuffer::nextBoundary(int pos) const {
    if (pos >= m_text.size()) return m_text.size();
    if (pos + 1 < m_text.size() && m_text.at(pos).isHighSurrogate() && m_text.at(pos + 1).isLowSurrogate())
        return pos + 2;
    return pos + 1;
}

void ImeBuffer::seed(const QString &text, int selectionStart, int selectionEnd) {
    m_text = text;
    m_anchor = clamp(selectionStart);
    m_cursor = clamp(selectionEnd);
    m_preedit.clear();
    m_preeditCursor = -1;
}

bool ImeBuffer::removeSelection() {
    if (m_cursor == m_anchor) return false;
    int from = qMin(m_cursor, m_anchor), to = qMax(m_cursor, m_anchor);
    m_text.remove(from, to - from);
    m_cursor = m_anchor = from;
    return true;
}

QString ImeBuffer::selectedText() const {
    int from = qMin(m_cursor, m_anchor), to = qMax(m_cursor, m_anchor);
    return m_text.mid(from, to - from);
}

void ImeBuffer::apply(const QString &commit, int replacementStart, int replacementLength, const QString &preedit,
                      int preeditCursor, const Selection &selection) {
    const bool gettingInput = !commit.isEmpty() || preedit != m_preedit || replacementLength > 0;
    if (gettingInput) removeSelection();

    // The cursor after the commit string went in, computed before the
    // replacement moves it (as QWidgetLineControl does).
    int c = m_cursor;
    if (replacementStart <= 0) c += commit.size() - qMin(-replacementStart, replacementLength);

    m_cursor = qBound(0, m_cursor + replacementStart, m_text.size());
    if (replacementLength > 0) {
        int len = qMin(replacementLength, m_text.size() - m_cursor);
        m_text.remove(m_cursor, len);
    }
    if (!commit.isEmpty()) {
        m_text.insert(m_cursor, commit);
        m_cursor += commit.size();
    }
    m_cursor = clamp(c);
    m_anchor = m_cursor;

    if (selection.present) {
        m_cursor = clamp(selection.start + selection.length);
        m_anchor = selection.length ? clamp(selection.start) : m_cursor;
    }

    m_preedit = preedit;
    m_preeditCursor = preedit.isEmpty() ? -1 : (preeditCursor < 0 ? preedit.size() : qMin(preeditCursor, preedit.size()));
}

bool ImeBuffer::backspace() {
    if (!m_preedit.isEmpty()) {
        // An input method that sends a key while composing has lost track of
        // its preedit; drop it rather than delete committed text under it.
        m_preedit.clear();
        m_preeditCursor = -1;
        return true;
    }
    if (removeSelection()) return true;
    if (m_cursor == 0) return false;
    int from = prevBoundary(m_cursor);
    m_text.remove(from, m_cursor - from);
    m_cursor = m_anchor = from;
    return true;
}

bool ImeBuffer::deleteForward() {
    if (!m_preedit.isEmpty()) {
        m_preedit.clear();
        m_preeditCursor = -1;
        return true;
    }
    if (removeSelection()) return true;
    if (m_cursor >= m_text.size()) return false;
    int to = nextBoundary(m_cursor);
    m_text.remove(m_cursor, to - m_cursor);
    return true;
}

bool ImeBuffer::moveCursor(int direction) {
    if (!m_preedit.isEmpty()) return false;
    int to;
    if (hasSelection())
        to = direction < 0 ? qMin(m_cursor, m_anchor) : qMax(m_cursor, m_anchor);
    else
        to = direction < 0 ? prevBoundary(m_cursor) : nextBoundary(m_cursor);
    if (to == m_cursor && to == m_anchor) return false;
    m_cursor = m_anchor = to;
    return true;
}

bool ImeBuffer::moveCursorTo(int position) {
    if (!m_preedit.isEmpty()) return false;
    int to = clamp(position);
    if (to == m_cursor && to == m_anchor) return false;
    m_cursor = m_anchor = to;
    return true;
}

void ImeBuffer::insert(const QString &s) {
    m_preedit.clear();
    m_preeditCursor = -1;
    removeSelection();
    m_text.insert(m_cursor, s);
    m_cursor += s.size();
    m_anchor = m_cursor;
}

ImeState ImeBuffer::state() const {
    ImeState st;
    if (m_preedit.isEmpty()) {
        st.text = m_text;
        // The ABI has no selection direction; programs expect start <= end.
        st.selectionStart = qMin(m_anchor, m_cursor);
        st.selectionEnd = qMax(m_anchor, m_cursor);
        return st;
    }
    st.text = m_text.left(m_cursor) + m_preedit + m_text.mid(m_cursor);
    st.composingStart = m_cursor;
    st.composingEnd = m_cursor + m_preedit.size();
    st.selectionStart = st.selectionEnd = m_cursor + m_preeditCursor;
    return st;
}

Reseed classifyReseed(const ImeBuffer &buf, const ImeState &lastReported, const QString &text, int selectionStart,
                      int selectionEnd) {
    const int from = qMin(selectionStart, selectionEnd), to = qMax(selectionStart, selectionEnd);
    if (text == lastReported.text && from == lastReported.selectionStart && to == lastReported.selectionEnd)
        return Reseed::Unchanged;
    if (!buf.preedit().isEmpty() && !buf.hasSelection() && from == to && text == buf.text() && from == buf.cursor())
        return Reseed::KeepPreedit;
    return Reseed::Replace;
}
