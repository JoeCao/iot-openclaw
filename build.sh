#!/bin/bash

# 一键编译脚本 - 支持多平台构建
# 输出目录
OUTPUT_DIR="dist"
BINARY_NAME="iot-openclaw"
VERSION=$(git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME=$(date -u '+%Y-%m-%d_%H:%M:%S')

# 颜色输出
GREEN='\033[0;32m'
BLUE='\033[0;34m'
RED='\033[0;31m'
NC='\033[0m' # No Color

echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}  IoT OpenClaw 多平台编译脚本${NC}"
echo -e "${BLUE}  Version: ${VERSION}${NC}"
echo -e "${BLUE}========================================${NC}"

# 清理旧的构建文件
echo -e "${GREEN}[1/4] 清理旧的构建文件...${NC}"
rm -rf ${OUTPUT_DIR}
mkdir -p ${OUTPUT_DIR}

# 构建信息
LDFLAGS="-s -w -X main.Version=${VERSION} -X main.BuildTime=${BUILD_TIME}"

# 定义平台和架构（兼容 Bash 3.x）
PLATFORMS=(
    "windows-amd64:windows:amd64:.exe"
    "darwin-arm64:darwin:arm64:"
    "linux-amd64:linux:amd64:"
)

echo -e "${GREEN}[2/4] 开始编译...${NC}"

# 编译各平台
for platform in "${PLATFORMS[@]}"; do
    IFS=':' read -r PLATFORM_KEY GOOS GOARCH EXT <<< "$platform"

    OUTPUT_NAME="${OUTPUT_DIR}/${PLATFORM_KEY}/${BINARY_NAME}${EXT}"
    PLATFORM_DIR="${OUTPUT_DIR}/${PLATFORM_KEY}"

    echo -e "${BLUE}  编译 ${PLATFORM_KEY}...${NC}"

    mkdir -p ${PLATFORM_DIR}

    # 编译
    env GOOS=${GOOS} GOARCH=${GOARCH} go build -ldflags="${LDFLAGS}" -o ${OUTPUT_NAME} .

    if [ $? -ne 0 ]; then
        echo -e "${RED}  ✗ ${PLATFORM_KEY} 编译失败${NC}"
        exit 1
    fi

    echo -e "${GREEN}  ✓ ${PLATFORM_KEY} 编译成功${NC}"
done

echo -e "${GREEN}[3/4] 复制配置文件...${NC}"

# 复制配置文件到各平台目录
for platform in "${PLATFORMS[@]}"; do
    IFS=':' read -r PLATFORM_KEY GOOS GOARCH EXT <<< "$platform"
    PLATFORM_DIR="${OUTPUT_DIR}/${PLATFORM_KEY}"

    # 复制配置示例文件
    cp config.yaml.example ${PLATFORM_DIR}/config.yaml
    cp .env.example ${PLATFORM_DIR}/.env.example
    cp README.md ${PLATFORM_DIR}/

    # 创建 README
    cat > ${PLATFORM_DIR}/INSTALL.txt <<EOF
IoT OpenClaw - ${PLATFORM_KEY}
================================

版本: ${VERSION}
编译时间: ${BUILD_TIME}

使用说明:
1. 配置环境变量或编辑 config.yaml 配置文件
   - 推荐使用环境变量: 复制 .env.example 为 .env 并编辑
   - 或者编辑 config.yaml 配置文件

2. 运行程序:
   - Windows: iot-openclaw.exe
   - macOS/Linux: ./iot-openclaw

配置说明:
- AMQP_HOST: AMQP 服务器地址
- AMQP_USERNAME: AMQP 用户名
- AMQP_PASSWORD: AMQP 密码
- AMQP_VHOST: AMQP 虚拟主机
- AMQP_QUEUE: AMQP 队列名称
- OPENCLAW_URL: OpenClaw webhook 地址
- OPENCLAW_TOKEN: OpenClaw 认证 token
- OPENCLAW_AGENT_ID: OpenClaw agent ID

更多信息请查看 README.md 文件。
EOF

    echo -e "${BLUE}  ✓ ${PLATFORM_KEY} 配置文件已复制${NC}"
done

echo -e "${GREEN}[4/4] 创建压缩包...${NC}"

# 创建压缩包
cd ${OUTPUT_DIR}
for platform in "${PLATFORMS[@]}"; do
    IFS=':' read -r PLATFORM_KEY GOOS GOARCH EXT <<< "$platform"

    if [[ "$PLATFORM_KEY" == "windows"* ]]; then
        # Windows 使用 zip
        zip -r -q "${BINARY_NAME}-${PLATFORM_KEY}-${VERSION}.zip" ${PLATFORM_KEY}/
        echo -e "${BLUE}  ✓ ${BINARY_NAME}-${PLATFORM_KEY}-${VERSION}.zip${NC}"
    else
        # macOS/Linux 使用 tar.gz
        tar -czf "${BINARY_NAME}-${PLATFORM_KEY}-${VERSION}.tar.gz" ${PLATFORM_KEY}/
        echo -e "${BLUE}  ✓ ${BINARY_NAME}-${PLATFORM_KEY}-${VERSION}.tar.gz${NC}"
    fi
done
cd ..

echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}  编译完成！${NC}"
echo -e "${GREEN}========================================${NC}"
echo -e "输出目录: ${OUTPUT_DIR}/"
echo -e ""
echo -e "目录结构:"
tree -L 2 ${OUTPUT_DIR} 2>/dev/null || ls -lh ${OUTPUT_DIR}/

echo -e ""
echo -e "${BLUE}提示: 可执行文件和配置文件位于 ${OUTPUT_DIR}/ 目录下${NC}"
