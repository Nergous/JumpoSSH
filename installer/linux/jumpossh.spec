# Wraps the prebuilt binary (see installer/linux/build.sh); nothing is compiled here.
# Build: rpmbuild -bb --define "ver 1.0.0" --define "srcdir /path/with/files" jumpossh.spec
%global debug_package %{nil}
%global __strip /bin/true

Name:           jumpossh
Version:        %{ver}
Release:        1
Summary:        SSH launcher with jump hosts and an embedded terminal
License:        MIT
BuildArch:      x86_64
# Library dependencies (GTK3, WebKitGTK 4.1, glibc) are found from the binary automatically.
Recommends:     gnome-keyring

%description
Pick a server from a list and get a terminal tab, connecting through a chain of
jump hosts. Passwords are kept in the system keyring (Secret Service).

%install
install -Dm755 %{srcdir}/jumpossh %{buildroot}%{_bindir}/jumpossh
install -Dm644 %{srcdir}/jumpossh.desktop %{buildroot}%{_datadir}/applications/jumpossh.desktop
install -Dm644 %{srcdir}/jumpossh.png %{buildroot}%{_datadir}/icons/hicolor/256x256/apps/jumpossh.png
install -Dm644 %{srcdir}/LICENSE %{buildroot}%{_licensedir}/jumpossh/LICENSE

%files
%license %{_licensedir}/jumpossh/LICENSE
%{_bindir}/jumpossh
%{_datadir}/applications/jumpossh.desktop
%{_datadir}/icons/hicolor/256x256/apps/jumpossh.png