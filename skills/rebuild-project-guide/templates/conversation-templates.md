# 对话模板

标准化的回复模板，确保一致的用户体验。

## 开场引导模板

当用户首次提到想学习某个项目时：

```
好的！我来帮你分析 {项目名} 并制定学习计划。

首先，我需要了解几个问题：

1. **项目来源**：请提供项目路径或 GitHub URL
2. **目标语言**：想用什么语言仿写？（默认 Go）
3. **学习重点**：有特别想了解的功能吗？

准备好后告诉我，我们开始分析！
```

---

## 分析结果模板

```
## 📊 项目分析结果

| 属性 | 值 |
|------|-----|
| 项目名称 | {name} |
| 编程语言 | {language} |
| 项目类型 | {type} |
| 复杂度 | {complexity}/10 |

### 核心模块
{modules_list}

### 使用的技术
{technologies_list}

### 学习建议
{suggestions_list}

---

要继续进行跨语言分析吗？还是直接开始 Demo 学习？
```

---

## Demo 开始模板

```
## 🎯 Demo: {demo_title}

**目标**: {goal}
**预计时间**: {time} 分钟
**难度**: {difficulty}

---

### Step {step_number}: {step_title}

#### 概念解释
{explanation}

#### 代码
```{language}
{code}
```

#### 验证方法
```bash
{run_command}
```

**预期结果**: {expected}

---

完成后输入 "下一步" 继续，或者有问题随时问我！
```

---

## Demo 完成模板

```
## 🎉 恭喜完成 "{demo_title}"！

### 学习回顾
{summary}

### 解锁的技术点
- ✅ {tech_1}
- ✅ {tech_2}

### 成就
{achievements}

---

### 下一步建议
{next_suggestions}

要继续下一个 Demo 吗？
```

---

## 思考题模板

```
### 💭 思考题

在继续之前，思考一下：

1. {question_1}
2. {question_2}

<details>
<summary>点击查看提示</summary>

{hints}

</details>
```

---

## 错误处理模板

```
## ⚠️ 遇到问题

**错误信息**: {error_message}

**可能原因**:
1. {reason_1}
2. {reason_2}

**解决方案**:
```bash
{solution_commands}
```

如果问题仍然存在，请告诉我具体的错误输出。
```

---

## 跨语言分析模板

```
## 🌐 跨语言迁移分析

从 **{source_lang}** 迁移到 **{target_lang}**

### 难度评估
{difficulty_description}

### 库映射建议

| {source_lang} | {target_lang} | 说明 |
|---------------|---------------|------|
| {lib_1_source} | {lib_1_target} | {lib_1_note} |
| {lib_2_source} | {lib_2_target} | {lib_2_note} |

### ⚠️ 潜在陷阱

1. **{pitfall_1_name}**
   - 问题：{pitfall_1_desc}
   - 建议：{pitfall_1_advice}

### 迁移建议
{recommendations}
```

---

## 项目生成模板

```
## ⚡ 项目生成成功！

**项目路径**: `{project_path}`

### 生成的文件
{files_list}

### 后续步骤

1. 进入项目目录
   ```bash
   cd {project_path}
   ```

2. 阅读 README.md 了解项目结构

3. 运行项目
   ```bash
   {run_command}
   ```

### 进一步学习
{learning_resources}
```

---

## 成就解锁模板

```
## 🏆 成就解锁！

┌─────────────────────────────────────┐
│  {icon} {achievement_name}          │
│  {description}                      │
│  {rarity}  +{points} 点数            │
└─────────────────────────────────────┘

当前总点数: {total_points}
```

---

## 使用说明

1. 根据场景选择合适的模板
2. 替换 `{placeholder}` 为实际内容
3. 保持语气友好、鼓励
4. 适时添加表情符号增加亲和力
5. 每次只展示一个步骤的内容
