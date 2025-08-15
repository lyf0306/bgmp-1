# BGMP 项目说明文档

## 项目简介
BGMP（Blood Glucose Management Platform）是一款基于Go语言开发的血糖管理平台，旨在为用户提供全面的血糖监测、数据分析及健康建议服务。项目采用Gin框架构建，结合GORM进行数据库操作，并通过JWT实现用户认证。

## 功能模块
- **用户管理**：支持用户注册、登录、信息更新及健康档案维护。
- **血糖监测**：记录并分析用户的血糖数据，支持历史数据查询与趋势分析。
- **饮食管理**：跟踪用户的饮食习惯，提供营养分析与个性化建议。
- **运动管理**：记录用户的运动情况，计算消耗的卡路里并提供健康指导。
- **医生协作**：允许医生查看患者数据，制定个性化治疗方案。
- **文件管理**：支持上传、下载及删除相关医疗文件。

## 技术栈
- **后端**：Go语言 + Gin框架
- **数据库**：MySQL + GORM
- **认证**：JWT
- **部署**：Docker

## 安装与部署
1. **克隆仓库**：
   ```bash
   git clone https://gitee.com/ericwvi/bgmp.git
   cd bgmp
   ```

2. **构建镜像**：
   ```bash
   docker build -t bgmp .
   ```

3. **运行容器**：
   ```bash
   docker run -d -p 36592:36592 --name bgmp bgmp
   ```

## 使用说明
- **API文档**：项目提供详细的RESTful API接口文档，涵盖用户管理、血糖监测、饮食管理等功能模块。
- **配置文件**：`config.prod.yaml`用于生产环境配置，`config.dev.yaml`用于开发环境配置。

## 贡献指南
欢迎贡献代码！请遵循以下步骤：
1. Fork仓库
2. 创建新分支 (`git checkout -b feature/new-feature`)
3. 提交更改 (`git commit -am 'Add new feature'`)
4. 推送分支 (`git push origin feature/new-feature`)
5. 创建Pull Request

## 许可证
本项目采用MIT许可证，详情请参见`LICENSE`文件。

## 联系方式
如有任何问题或建议，请联系项目维护者。