# 第 7 章 让页面有样式和交互

上一章的浏览器只拿到了一个 HTML 文件。这一章不修改 FGO 程序，而是往同一个 `web` 目录里增加脚本，并通过 Tailwind CSS 的 Play CDN 给页面加上样式。服务器不需要理解 Tailwind 或 JavaScript，它仍然只按路径把文件送出去。

## 本章目标

让 `web` 目录里有两个文件：`index.html` 和 `app.js`。页面加载后：

1. 浏览器从 CDN 加载 Tailwind CSS，页面根据 HTML 里的 Tailwind 类名呈现颜色、间距和圆角。
2. 按钮下方的文字从“JavaScript 还没有运行。”变成点击次数。
3. 每次点击按钮，文字里的次数增加一。

## 更新首页

把 `web/index.html` 改为下面这样：

<<< @/guide/tutorial/snippets/07-index.html

和上一章相比，`<head>` 里多了两个脚本：

1. `<script src="https://cdn.jsdelivr.net/npm/@tailwindcss/browser@4"></script>` 从 jsDelivr 加载 Tailwind CSS v4 的 Play CDN。它会扫描 HTML 里的 `class` 属性，在浏览器中生成对应的样式。
2. `<script src="app.js" defer></script>` 告诉浏览器去取同一目录下的 `app.js`，`defer` 让脚本在 HTML 解析完成后再执行，因此脚本里能找到页面上的按钮。

页面元素的样式直接写在 `class` 里：例如 `min-h-screen` 让 `body` 至少占满视口高度，`bg-slate-950` 设置深色背景，`rounded-2xl` 和 `shadow-2xl` 给卡片边框与阴影，`bg-emerald-500` 和 `hover:bg-emerald-400` 设置按钮颜色与悬停状态，`sm:p-10` 在较宽屏幕上增加内边距。`<body>` 里还增加了按钮和一段带 `id="greeting"` 的提示文字；脚本通过这两个 `id` 找到它们，`aria-live="polite"` 则让屏幕阅读器在文字变化时也会读出来。

## 为什么没有 style.css

这一章不再创建本地的 `style.css`，也不使用手写 CSS。Tailwind 是工具类 CSS 框架：样式由 HTML 元素上的类名组合出来，Play CDN 负责把用到的类编译成浏览器加载的样式表。因此页面里没有 `<link rel="stylesheet" ...>`，`web` 目录里也只需要 `index.html` 和 `app.js`。

Play CDN 适合学习和快速试验，页面每次加载时由浏览器生成样式，而且需要从 CDN 下载脚本。正式项目通常会用构建工具预先生成 CSS，不走 Play CDN；本教程为了保持项目简单，只要求你能直接运行起来。网络不可用时页面仍然能显示文字和按钮，但 Tailwind 样式不会加载。

## 添加脚本

在 `web` 目录创建 `app.js`：

<<< ../../../example/doc-startup/07-web-page/web/app.js

脚本做的都是浏览器里的事：

1. 用 `document.querySelector` 找到按钮和提示文字，找不到时两个变量会是 `null`。
2. 只有两个元素都存在时才注册点击事件，避免页面结构改坏后脚本直接报错。
3. 每点击一次，把计数加一，再通过 `textContent` 更新提示文字。模板字符串里的 `${clicks}` 是 JavaScript 的插值写法，和 FGO 的字符串语法无关。

这段脚本在浏览器里运行，不在 FGO 程序里运行。服务器只负责把 `app.js` 这个文件原样交给浏览器。

## 浏览器怎样取齐文件和样式

如果服务器还在运行，直接刷新浏览器即可；如果已经停止，在项目根重新执行 `fgo run .`。打开 `http://localhost:8080/` 后，浏览器依次做这些事：

1. 请求 `/`，服务器返回 `web/index.html`。
2. 解析 HTML 时看到 Tailwind Play CDN 和 `app.js` 的引用，于是向 CDN 请求 Tailwind 脚本，并向自己的服务器请求 `/app.js`。
3. 服务器根据请求路径在 `web` 目录里找到 `app.js` 并返回；Tailwind 脚本扫描 HTML 里的 `class` 类名并生成样式。
4. 浏览器应用生成的样式，执行脚本，页面上的按钮就能响应点击。

可以在浏览器的开发者工具网络面板里看到请求：`/` 和 `/app.js` 由本地服务器返回，`@tailwindcss/browser@4` 来自 CDN。Tailwind 的样式是浏览器根据 HTML 的类名生成的，不在 `web` 目录里。请求 `/style.css` 会得到 `404`，因为这个页面已经没有本地样式表。

可以直接请求本地文件，确认服务器只提供实际存在的文件：

```bash
curl -I http://localhost:8080/
curl -I http://localhost:8080/app.js
curl -I http://localhost:8080/style.css
```

前两个响应是 `200 OK`，`/style.css` 是 `404 Not Found`。继续请求一个没有创建的路径，例如 `curl -I http://localhost:8080/missing.css`，也会得到 `404`。

## 试着改一改

保持服务器运行，把 `index.html` 里按钮上的 `bg-emerald-500` 改成 `bg-sky-500`，保存后刷新浏览器。按钮颜色应当随之变化，不需要重启服务器，也不需要重新运行 `fgo`；如果浏览器仍显示旧样式，强制刷新一次。

再关闭脚本的加载，例如临时把 `app.js` 改名为 `app.js.bak`。先在开发者工具里勾选禁用缓存，或者使用无痕窗口，然后刷新：页面样式仍由 CDN 生成，但按钮不会更新文字，浏览器还会因为找不到 `/app.js` 而收到 404。把文件名改回 `app.js` 后刷新，交互恢复。这说明页面和本地脚本必须同时存在，引用路径也必须和实际文件名一致。

## 检查点

1. 首页能看到 Tailwind 生成的样式，不需要本地 `style.css`，也不需要在 FGO 项目里写 CSS。
2. 点击按钮后提示文字增加次数，刷新页面后计数从零开始；计数只保存在浏览器的当前页面里，没有发给服务器。
3. 修改 HTML 里的 Tailwind 类名或 `app.js` 后刷新浏览器即可看到新内容，FGO 程序没有重新构建。
4. 服务器按请求路径在 `web` 目录里查找文件，教程中没有创建的文件（包括 `style.css`）得到 404。

站点已经能完整显示和工作。最后一章整理启动时的输出，把两个文件登记到程序里，并用一个循环打印它们的访问路径。

[上一章：接入 HTTP](/guide/tutorial/06-http-server) · [下一章：收束最终程序](/guide/tutorial/08-final-server)
