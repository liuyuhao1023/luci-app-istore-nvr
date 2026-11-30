#!/bin/sh
set -e

# OpenWrt / Alpine APK 标准打包脚本 (遵循 APK v2 复合 Gzip Stream 规范与 iStoreOS 规范)
PKG_NAME="luci-app-nvr-manager"
PKG_VERSION="1.0.1-r1"
PKG_ARCH="${1:-${PKG_ARCH:-x86_64}}"
BUILD_DIR="/tmp/apk_build_$$"
OUTPUT_DIR="$(pwd)/bin"
APK_FILE="${OUTPUT_DIR}/${PKG_NAME}-${PKG_VERSION}.apk"

echo ">>> 开始构建 OpenWrt APK 标准安装包 (${PKG_ARCH}): ${APK_FILE}"

rm -rf "$BUILD_DIR"
mkdir -p "$BUILD_DIR/control" "$BUILD_DIR/data" "$OUTPUT_DIR"

# 1. 拷贝数据文件到 data 分区
mkdir -p "$BUILD_DIR/data/etc/config"
mkdir -p "$BUILD_DIR/data/etc/init.d"
mkdir -p "$BUILD_DIR/data/usr/share/luci/menu.d"
mkdir -p "$BUILD_DIR/data/usr/share/rpcd/acl.d"
mkdir -p "$BUILD_DIR/data/www/luci-static/resources/view/nvr-manager"

cp -r openwrt/luci-app-nvr-manager/root/etc/config/* "$BUILD_DIR/data/etc/config/"
cp -r openwrt/luci-app-nvr-manager/root/etc/init.d/* "$BUILD_DIR/data/etc/init.d/"
cp -r openwrt/luci-app-nvr-manager/root/usr/share/luci/menu.d/* "$BUILD_DIR/data/usr/share/luci/menu.d/"
cp -r openwrt/luci-app-nvr-manager/root/usr/share/rpcd/acl.d/* "$BUILD_DIR/data/usr/share/rpcd/acl.d/"
cp -r openwrt/luci-app-nvr-manager/htdocs/luci-static/resources/view/nvr-manager/* "$BUILD_DIR/data/www/luci-static/resources/view/nvr-manager/"

chmod 755 "$BUILD_DIR/data/etc/init.d/nvr-manager"

# 计算数据包大小 (以字节计算)
SIZE=$(du -sb "$BUILD_DIR/data" 2>/dev/null | awk '{print $1}')
[ -z "$SIZE" ] && SIZE=$(du -sk "$BUILD_DIR/data" 2>/dev/null | awk '{print $1 * 1024}')
[ -z "$SIZE" ] && SIZE=65536

# 2. 写入 .PKGINFO 元数据到 control 分区
cat << EOF > "$BUILD_DIR/control/.PKGINFO"
pkgname = ${PKG_NAME}
pkgver = ${PKG_VERSION}
pkgdesc = LuCI support for OpenWrt NVR Camera Management System
url = https://github.com/liuyuhao1023/luci-app-istore-nvr
builddate = $(date +%s)
packager = liuyuhao1023
size = ${SIZE}
arch = ${PKG_ARCH}
origin = ${PKG_NAME}
maintainer = liuyuhao1023
license = MIT
depend = luci-base
EOF

# 3. 写入 .post-install 触发脚本到 control 分区
cat << 'EOF' > "$BUILD_DIR/control/.post-install"
#!/bin/sh
chmod 755 /etc/init.d/nvr-manager 2>/dev/null || true
rm -rf /tmp/luci-indexcache /tmp/luci-modulecache/
/etc/init.d/rpcd reload 2>/dev/null || true
exit 0
EOF
chmod +x "$BUILD_DIR/control/.post-install"

# 4. 写入 .pre-deinstall 卸载触发脚本到 control 分区
cat << 'EOF' > "$BUILD_DIR/control/.pre-deinstall"
#!/bin/sh
/etc/init.d/nvr-manager stop 2>/dev/null || true
/etc/init.d/nvr-manager disable 2>/dev/null || true
exit 0
EOF
chmod +x "$BUILD_DIR/control/.pre-deinstall"

# 5. 生成标准 APK 多段连续 Gzip 归档 (Control Stream + Data Stream)
tar -czf "$BUILD_DIR/control.tar.gz" -C "$BUILD_DIR/control" .
tar -czf "$BUILD_DIR/data.tar.gz" -C "$BUILD_DIR/data" .

cat "$BUILD_DIR/control.tar.gz" "$BUILD_DIR/data.tar.gz" > "$APK_FILE"

rm -rf "$BUILD_DIR"
echo ">>> 成功生成符合规范的 APK 安装包: $APK_FILE"
