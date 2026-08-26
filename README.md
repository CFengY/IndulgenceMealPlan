# 放纵餐计划

>go后端学习中。。。。<br>
>功能不完善，正在逐步增添新功能中。。。   
>前端完全是vibe coding   
>claude code + GLM 5.1 + UI/UX skill

## 启动流程
- 拉取仓库
  
- 进入 **frontend** 
  
- 在终端输入<br>
  
    `npm install` 安装依赖    
    `npm run dev` 运行前端应用

- 另起一个终端  
  
- 进入项目目录    
  
    `go mod tidy` 安装依赖包    
    `go run main.go` 启动后端应用

- 记得修改 **config.yaml** 文件
  
- 浏览器中输入地址 **http://localhost:3000**

## 运行界面展示

![alt text](./readme.image/login.png)

![alt text](./readme.image/mainpage.png)

![alt text](./readme.image/allmeals.png)

![alt text](./readme.image/addpage.png)

![alt text](./readme.image/rangeSearch.png)

![alt text](./readme.image/alldays.png)

## AI助手

![alt text](./readme.image/助手.png)

![alt text](./readme.image/功能1.png)

## 健康目标与营养预算

登录后先进入“营养目标”填写性别、年龄、身高、体重、活动水平和目标（减脂/维持/增肌）。系统使用 Mifflin–St Jeor 公式与活动系数估算每日热量、蛋白质、脂肪和碳水预算；首页会展示当天及本周的已摄入、目标和剩余额度。

该结果用于一般饮食记录和自我管理，不构成医疗或临床营养建议。存在疾病、孕哺或特殊饮食需求时，请咨询专业人士。

## 放纵餐计划

在“放纵餐计划”中预先录入一顿计划餐的营养数据。系统会把它叠加到对应日期和自然周的真实摄入中，展示模拟后的剩余额度；计划餐不会写入真实用餐记录。
