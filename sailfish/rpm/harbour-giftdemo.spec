# harbour-giftdemo.spec - packages the gift demo for Sailfish OS, following
# the Harbour rules: the executable as /usr/bin/harbour-giftdemo, everything
# else private under /usr/share/harbour-giftdemo, icons and the desktop file
# in their standard places.
#
# Layout C of sailfish/shim/gift_host.h: the executable is the Qt / Silica
# launcher (C++), which loads the gift program, a Go library
# (-buildmode=c-shared), from /usr/share/harbour-giftdemo/lib through its
# RPATH $ORIGIN/../share/harbour-giftdemo/lib.
#
# Nothing is compiled here: sailfish/scripts/build-rpm.sh builds the Go
# library (with cgo, gcc of the Sailfish OS build environment) and the
# launcher and passes the directory holding them as %%{giftstage}:
#
#   rpmbuild -bb --define "giftstage /path/to/stage" [--define "giftrelease R"] harbour-giftdemo.spec
#
# giftrelease is the release, which build-rpm.sh makes unique per build (the
# UTC time, digits only as Harbour wants it) so that a rebuilt package
# replaces an installed one.

Name:       harbour-giftdemo
Summary:    Gift demo: a Go user interface inside a Silica application
Version:    0.1.0
Release:    %{?giftrelease}%{!?giftrelease:1}
License:    BSD-2-Clause
URL:        https://github.com/worldiety/gift
BuildArch:  aarch64

# libgiftapp.so is private: no one else may link to it (Harbour forbids
# Provides of private libraries), and the launcher dlopens it, so it is no
# Requires either.
%global __provides_exclude_from ^%{_datadir}/.*$
%global __requires_exclude ^libgift.*$

# The binaries come stripped from the build script; a debuginfo package would
# only be empty (and Harbour does not take them).
%global debug_package %{nil}

# The QML imports Sailfish.Silica; the libraries come as automatic Requires.
Requires:   sailfishsilica-qt5 >= 0.10.9

%description
A counter and a text field written in Go with gift, rendered by Ebitengine
into an OpenGL ES framebuffer object of a Qt Quick item on a Silica page.
A proof of concept of gift on Sailfish OS.

%prep
# Nothing to unpack: see the header.

%build
# Nothing to build: see the header.

%install
rm -rf %{buildroot}
install -D -m 0755 %{giftstage}/harbour-giftdemo %{buildroot}%{_bindir}/%{name}
install -D -m 0755 %{giftstage}/lib/libgiftapp.so %{buildroot}%{_datadir}/%{name}/lib/libgiftapp.so
mkdir -p %{buildroot}%{_datadir}/%{name}/qml
cp -R %{giftstage}/qml/. %{buildroot}%{_datadir}/%{name}/qml/
find %{buildroot}%{_datadir}/%{name}/qml -type d -exec chmod 0755 {} +
find %{buildroot}%{_datadir}/%{name}/qml -type f -exec chmod 0644 {} +
install -D -m 0644 %{giftstage}/%{name}.desktop %{buildroot}%{_datadir}/applications/%{name}.desktop
for size in 86x86 108x108 128x128 172x172; do
    install -D -m 0644 %{giftstage}/icons/$size/apps/%{name}.png \
        %{buildroot}%{_datadir}/icons/hicolor/$size/apps/%{name}.png
done

%files
%defattr(-,root,root,-)
%{_bindir}/%{name}
%{_datadir}/%{name}
%{_datadir}/applications/%{name}.desktop
%{_datadir}/icons/hicolor/*/apps/%{name}.png
