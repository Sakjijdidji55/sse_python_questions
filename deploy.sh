#!/bin/bash

# 中山大学刷题平台部署脚本
# 使用方法: ./deploy.sh [环境] [选项]
# 环境: dev, prod
# 选项: --build-only, --no-build, --restart-only

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 打印信息函数
print_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# 检查必要的命令
check_requirements() {
    print_info "检查部署环境..."
    
    commands=("docker" "docker-compose" "git")
    for cmd in "${commands[@]}"; do
        if ! command -v $cmd &> /dev/null; then
            print_error "$cmd 未安装，请先安装后再运行部署脚本"
            exit 1
        fi
    done
    
    print_success "环境检查通过"
}

# 环境配置
ENV=${1:-dev}
BUILD_ONLY=false
NO_BUILD=false
RESTART_ONLY=false

# 解析参数
for arg in "$@"; do
    case $arg in
        --build-only)
            BUILD_ONLY=true
            shift
            ;;
        --no-build)
            NO_BUILD=true
            shift
            ;;
        --restart-only)
            RESTART_ONLY=true
            shift
            ;;
    esac
done

print_info "部署环境: $ENV"
print_info "构建选项: BUILD_ONLY=$BUILD_ONLY, NO_BUILD=$NO_BUILD, RESTART_ONLY=$RESTART_ONLY"

# 设置环境变量
if [ "$ENV" = "prod" ]; then
    COMPOSE_FILE="docker-compose.prod.yml"
    ENV_FILE=".env.prod"
else
    COMPOSE_FILE="docker-compose.yml"
    ENV_FILE=".env"
fi

# 检查环境配置文件
check_env_files() {
    print_info "检查环境配置文件..."
    
    # 检查后端配置
    if [ ! -f "backend/$ENV_FILE" ]; then
        print_warning "后端环境配置文件 backend/$ENV_FILE 不存在，将从示例文件复制"
        cp "backend/.env.example" "backend/$ENV_FILE"
        print_warning "请编辑 backend/$ENV_FILE 文件，配置正确的环境变量"
    fi
    
    # 检查前端配置
    local frontend_env_file
    if [ "$ENV" = "prod" ]; then
        frontend_env_file="frontend/.env.production"
    else
        frontend_env_file="frontend/.env.local"
    fi
    
    if [ ! -f "$frontend_env_file" ]; then
        print_warning "前端环境配置文件 $frontend_env_file 不存在，将从示例文件复制"
        cp "frontend/.env.example" "$frontend_env_file"
        print_warning "请编辑 $frontend_env_file 文件，配置正确的环境变量"
    fi
}

# 构建镜像
build_images() {
    if [ "$NO_BUILD" = true ] || [ "$RESTART_ONLY" = true ]; then
        print_info "跳过构建步骤"
        return
    fi
    
    print_info "开始构建Docker镜像..."
    
    cd backend
    
    # 停止现有容器
    print_info "停止现有容器..."
    docker-compose -f $COMPOSE_FILE down
    
    # 构建新镜像
    print_info "构建后端镜像..."
    docker-compose -f $COMPOSE_FILE build --no-cache
    
    print_success "镜像构建完成"
    
    if [ "$BUILD_ONLY" = true ]; then
        print_success "仅构建模式，构建完成后退出"
        exit 0
    fi
}

# 部署服务
deploy_services() {
    print_info "开始部署服务..."
    
    cd backend
    
    if [ "$RESTART_ONLY" = true ]; then
        print_info "重启现有服务..."
        docker-compose -f $COMPOSE_FILE restart
    else
        print_info "启动所有服务..."
        docker-compose -f $COMPOSE_FILE up -d
    fi
    
    # 等待服务启动
    print_info "等待服务启动..."
    sleep 10
    
    # 检查服务状态
    print_info "检查服务状态..."
    docker-compose -f $COMPOSE_FILE ps
    
    # 健康检查
    health_check
}

# 健康检查
health_check() {
    print_info "执行健康检查..."
    
    # 检查后端服务
    backend_url="http://localhost:8080/health"
    max_retries=30
    retry_count=0
    
    while [ $retry_count -lt $max_retries ]; do
        if curl -f -s $backend_url > /dev/null; then
            print_success "后端服务健康检查通过"
            break
        else
            print_info "等待后端服务启动... ($((retry_count + 1))/$max_retries)"
            sleep 2
            retry_count=$((retry_count + 1))
        fi
    done
    
    if [ $retry_count -eq $max_retries ]; then
        print_error "后端服务健康检查失败，请检查服务日志"
        docker-compose -f $COMPOSE_FILE logs backend
        return 1
    fi
    
    # 检查数据库连接
    print_info "检查数据库连接..."
    if docker-compose -f $COMPOSE_FILE exec -T mysql mysqladmin ping -h localhost --silent; then
        print_success "数据库连接正常"
    else
        print_warning "数据库连接检查失败"
    fi
    
    # 检查Redis连接
    print_info "检查Redis连接..."
    if docker-compose -f $COMPOSE_FILE exec -T redis redis-cli ping | grep -q PONG; then
        print_success "Redis连接正常"
    else
        print_warning "Redis连接检查失败"
    fi
}

# 数据库初始化
init_database() {
    print_info "初始化数据库..."
    
    # 等待MySQL启动
    sleep 5
    
    # 检查数据库是否已初始化
    cd backend
    if docker-compose -f $COMPOSE_FILE exec -T mysql mysql -u root -proot123456 -e "USE sysu_question_platform; SHOW TABLES;" > /dev/null 2>&1; then
        print_info "数据库已存在，跳过初始化"
    else
        print_info "执行数据库初始化..."
        docker-compose -f $COMPOSE_FILE exec -T mysql mysql -u root -proot123456 < ../database/schema.sql
        print_success "数据库初始化完成"
    fi
}

# 显示部署信息
show_deployment_info() {
    print_success "部署完成！"
    echo
    print_info "服务访问地址："
    echo "  前端: http://localhost:3000"
    echo "  后端: http://localhost:8080"
    echo "  API文档: http://localhost:8080/swagger/index.html"
    echo
    print_info "数据库连接信息："
    echo "  MySQL: localhost:3306"
    echo "  Redis: localhost:6379"
    echo
    print_info "常用命令："
    echo "  查看日志: docker-compose -f backend/$COMPOSE_FILE logs -f"
    echo "  停止服务: docker-compose -f backend/$COMPOSE_FILE down"
    echo "  重启服务: docker-compose -f backend/$COMPOSE_FILE restart"
    echo
}

# 清理函数
cleanup() {
    print_info "清理临时文件..."
    # 这里可以添加清理逻辑
}

# 错误处理
error_handler() {
    print_error "部署过程中发生错误，正在回滚..."
    cd backend
    docker-compose -f $COMPOSE_FILE down
    cleanup
    exit 1
}

# 设置错误处理
trap error_handler ERR

# 主流程
main() {
    print_info "开始部署中山大学刷题平台..."
    print_info "======================================="
    
    check_requirements
    check_env_files
    
    if [ "$RESTART_ONLY" != true ]; then
        build_images
        init_database
    fi
    
    deploy_services
    show_deployment_info
    
    print_success "部署完成！"
}

# 显示帮助信息
show_help() {
    echo "中山大学刷题平台部署脚本"
    echo
    echo "用法: $0 [环境] [选项]"
    echo
    echo "环境:"
    echo "  dev     开发环境 (默认)"
    echo "  prod    生产环境"
    echo
    echo "选项:"
    echo "  --build-only    仅构建镜像，不启动服务"
    echo "  --no-build      跳过构建，直接启动服务"
    echo "  --restart-only  仅重启现有服务"
    echo "  --help         显示帮助信息"
    echo
    echo "示例:"
    echo "  $0              # 部署开发环境"
    echo "  $0 prod         # 部署生产环境"
    echo "  $0 dev --build-only    # 仅构建开发环境镜像"
    echo "  $0 prod --restart-only # 重启生产环境服务"
}

# 检查是否显示帮助
if [ "$1" = "--help" ] || [ "$1" = "-h" ]; then
    show_help
    exit 0
fi

# 运行主流程
main