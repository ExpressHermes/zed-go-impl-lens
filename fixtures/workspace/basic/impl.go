package wsbasic

type EnglishGreeter struct{}

func (EnglishGreeter) Greet() string { return "hello" }

type LoudGreeter struct{}

func (g *LoudGreeter) Greet() string { return "HELLO" }

type NotAGreeter struct{}

func (NotAGreeter) Bark() string { return "woof" }
