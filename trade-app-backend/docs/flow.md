# 流程图信息（精简）

本文档用于给后续流程图绘制提供原始信息，聚焦当前项目最核心的 3 条业务流程：

- 商品发布与管理员审核流程
- 订单交易流程
- 争议单处理流程

---

## 1. 商品发布与管理员审核流程

### 参与者

- 卖家用户
- 管理员
- 系统

### 起点

- 卖家已登录
- 卖家调用 `POST /api/v1/listings` 创建商品
- 或卖家调用 `PATCH /api/v1/listings/{id}` 再次申请上架

### 关键状态

- `draft`
- `pending_review`
- `published`
- `archived`
- `rejected`

### 主流程

1. 卖家创建商品
2. 系统校验标题、描述、价格、图片数量/格式
3. 如果 `publish=false`，商品保持 `draft`
4. 如果 `publish=true`，商品进入 `pending_review`
5. 管理员查看待审核商品
6. 管理员审核：
   - 通过 -> `published`
   - 拒绝 -> `rejected`
7. `published` 商品才能在公开列表中展示，并允许下单

### 补充分支

- `archived` 商品可再次申请发布，重新进入 `pending_review`
- `rejected` 商品修改后也可再次申请发布，重新进入 `pending_review`

### 异常分支

- 参数非法 -> 返回校验错误
- 非商品所有者修改商品 -> 返回 `FORBIDDEN`
- 非管理员审核 -> 返回 `FORBIDDEN`
- 非法状态流转 -> 返回校验错误

### 相关接口

- `POST /api/v1/listings`
- `PATCH /api/v1/listings/{id}`
- `GET /api/v1/admin/listings`
- `POST /api/v1/admin/listings/{id}/approve`
- `POST /api/v1/admin/listings/{id}/reject`

---

## 2. 订单交易流程

### 参与者

- 买家
- 卖家
- 系统

### 起点

- 商品状态为 `published`
- 买家已登录

### 关键状态

订单状态：

- `pending_payment`
- `pending_shipment`
- `shipped`
- `completed`
- `cancelled`
- `disputed`
- `refunded`

商品状态：

- `published`
- `reserved`
- `sold`

### 主流程

1. 买家下单：`POST /api/v1/orders`
2. 系统检查商品是否可下单
3. 系统创建订单，订单状态为 `pending_payment`
4. 系统把商品状态改为 `reserved`
5. 买家支付：`POST /api/v1/orders/{id}/pay`
6. 订单状态变为 `pending_shipment`
7. 卖家发货：`POST /api/v1/orders/{id}/ship`
8. 订单状态变为 `shipped`
9. 买家确认收货：`POST /api/v1/orders/{id}/receive`
10. 订单状态变为 `completed`
11. 系统将商品状态改为 `sold`

### 取消分支

- 在 `pending_payment` 状态下，买家或卖家可以取消订单
- 订单变为 `cancelled`
- 商品从 `reserved` 恢复为 `published`

### 异常分支

- 买家购买自己的商品 -> 拒绝
- 商品不是 `published` -> 拒绝下单
- 非买家支付 -> 拒绝
- 非卖家发货 -> 拒绝
- 非买家确认收货 -> 拒绝
- 不符合状态机 -> 拒绝

### 相关接口

- `POST /api/v1/orders`
- `POST /api/v1/orders/{id}/cancel`
- `POST /api/v1/orders/{id}/pay`
- `POST /api/v1/orders/{id}/ship`
- `POST /api/v1/orders/{id}/receive`
- `GET /api/v1/users/me/orders`

---

## 3. 争议单处理流程

### 参与者

- 买家
- 卖家
- 管理员
- 系统

### 起点

- 订单已完成，即订单状态为 `completed`
- 买家发起争议

### 关键状态

订单状态：

- `completed`
- `disputed`
- `refunded`

争议单状态：

- `open`
- `resolved`

裁决结果：

- 买家胜诉：
  - `direct_refund`
  - `return_and_refund`
- 卖家胜诉：
  - `invalid`

### 主流程

1. 买家发起争议：`POST /api/v1/orders/{id}/disputes`
2. 系统检查：
   - 是否为该订单买家
   - 订单是否为 `completed`
3. 系统创建争议单，争议状态为 `open`
4. 系统把订单状态改为 `disputed`
5. 买家写入首条争议信息
6. 买家和卖家都可以持续追加消息流：`POST /api/v1/disputes/{id}/messages`
7. 管理员查看争议详情和消息记录
8. 管理员裁决：`POST /api/v1/admin/disputes/{id}/resolve`
9. 如果买家胜诉：
   - 订单状态变为 `refunded`
10. 如果卖家胜诉：
    - 订单状态恢复为 `completed`
11. 争议单状态变为 `resolved`

### 消息流规则

- 买家可以发消息
- 卖家可以发消息
- 当前实现里管理员主要负责查看与裁决，未单独开放管理员发消息接口
- 争议关闭后不能继续追加消息

### 异常分支

- 非买家发起争议 -> 拒绝
- 订单未完成就发起争议 -> 拒绝
- 同一订单重复发起争议 -> 拒绝
- 非买家/卖家追加消息 -> 拒绝
- 已解决争议继续发消息 -> 拒绝
- 管理员裁决结果与胜者不匹配 -> 拒绝

### 相关接口

- `POST /api/v1/orders/{id}/disputes`
- `GET /api/v1/disputes/{id}`
- `POST /api/v1/disputes/{id}/messages`
- `GET /api/v1/users/me/disputes`
- `GET /api/v1/admin/disputes`
- `POST /api/v1/admin/disputes/{id}/resolve`

---

## 4. 画图建议

如果后续要画流程图，建议拆成 3 张图：

1. 商品发布审核流程图
2. 订单交易流程图
3. 争议单处理流程图

推荐流程图节点类型：

- 开始/结束
- 用户动作
- 系统校验
- 状态变更
- 管理员决策
- 异常返回

推荐重点突出：

- 状态机变化
- 权限校验点
- 管理员介入点
- 正常分支与异常分支
