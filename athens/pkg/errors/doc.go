// Package errors provides a central interface to handling
// all errors in the Athens domain. It closely follows Upspin's error
// handling with a few differences that reflect the system design
// of the Athen's architecture. If you're unfamiliar with Upspin's error
// handling, we recommend that you read this article first before
// coming back here https://commandcenter.blogspot.com/2017/12/error-handling-in-upspin.html.
// Athen's errors are central around dealing with modules. So every error
// will most likely carry a Module and a Version inside of them. Furthermore,
// because Athens is designed to run on multiple clouds, we have to design
// our errors and our logger to be friendly with each other. Therefore,
// the logger's SystemError method, although it accepts any type of error,
// it knows how to deal with errors constructed from this package in a debuggable way.
// To construct an Athens error, call the errors.E function. The E function takes
// an Op and a variadic of any, but the values of the Error struct are what you can
// pass to it. Values such as the error Kind, Module, Version, Error Message,
// and Seveirty (seriousness of an error) are all optional. The only truly required value is
// the errors.Op so you can construct a traceable stack that leads to where
// the error happened. However, adding more information can help catch an issue
// quicker and would help Cloud Log Monitoring services be more efficient to maintainers
// as you can run queries on Athens Errors such as "Give me all errors of KindUnexpected"
// or "Give me all errors where caused by a particular Module"
// Package errors 提供了一个集中处理 Athens 域中所有错误的接口。
// 它紧密遵循 Upspin 的错误处理方式，但有一些反映 Athens 架构系统设计的差异。
// 如果你不熟悉 Upspin 的错误处理，我们建议你先阅读这篇文章，然后再回到这里：
// https://commandcenter.blogspot.com/2017/12/error-handling-in-upspin.html
// Athens 的错误主要围绕处理模块。因此每个错误很可能会携带 Module 和 Version。
// 此外，由于 Athens 设计为在多个云上运行，我们必须设计错误和日志记录器使其相互配合。
// 因此，日志记录器的 SystemError 方法虽然接受任何类型的错误，但它知道如何处理
// 以可调试方式从本包构建的错误。
// 要构建 Athens 错误，调用 errors.E 函数。E 函数接收一个 Op 和任意数量的参数，
// 但 Error 结构体的值就是你可以传递给它的内容。错误 Kind、Module、Version、
// 错误消息和 Severity（错误的严重程度）等值都是可选的。唯一真正必需的值是
// errors.Op，这样你可以构建一个可追踪的堆栈，指向错误发生的位置。
// 然而，添加更多信息可以帮助更快地发现问题，并帮助云日志监控服务对维护者更有效，
// 因为你可以在 Athens 错误上运行查询，例如"给我所有 KindUnexpected 的错误"
// 或"给我所有由特定模块导致的错误"
package errors
