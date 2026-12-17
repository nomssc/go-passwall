<h3 align="center">
  	<img src="assets/logo.webp" width="150"/><br/>
  	go-passwall
</h3>

<h6 align="center">
  	Multitool client for Passwall2
</h6>

<h6 align="center">
	<a href="#-where-it-came-from">Where it came from?</a> · <a href="#-before-we-begin">Before we begin...</a> · <a href="#-whats-inside">What’s inside?</a> · <a href="#-also">Also!</a> · <a href="#-also">Have an idea?</a> · <a href="#-thanks-to">Thanks to...</a>
</h6>

<h6 align="center">
	<a href="https://github.com/nomssc/go-passwall/releases/latest"><img src="https://img.shields.io/github/v/release/nomssc/go-passwall?colorA=F1F1F3&colorB=5DD5EC&style=for-the-badge"></a>
	<a href="LICENSE"><img src="https://img.shields.io/static/v1.svg?style=for-the-badge&label=License&message=MIT&logoColor=d9e0ee&colorA=F1F1F3&colorB=5DD5EC"/></a>
</h6>

&nbsp;

### <img src="https://raw.githubusercontent.com/Tarikul-Islam-Anik/Animated-Fluent-Emojis/master/Emojis/Travel%20and%20places/Wood.png" alt="Wood" width="25"/> Where it came from?

Sometimes, you may need to interact with [Passwall2](https://github.com/Openwrt-Passwall/openwrt-passwall2) from your own application. Typically, this involves writing a vast amount of repetitive calls using the [`os/exec`](https://pkg.go.dev/os/exec) or [`golang.org/x/crypto/ssh`](https://pkg.go.dev/golang.org/x/crypto/ssh) package - just to perform tasks like switching the active node or retrieving a list of subscriptions.

I encountered this exact issue while working on a small personal project. To address it, I decided to build this client on top of [`go-openwrt`](https://github.com/nomssc/go-openwrt/tree/main) - a package I previously developed to facilitate interaction with various pre-installed utilities on [OpenWrt](https://openwrt.org) routers.

You can find the details below. It’s very straightforward. Good luck!

&nbsp;

### <img src="https://raw.githubusercontent.com/Tarikul-Islam-Anik/Animated-Fluent-Emojis/master/Emojis/Travel%20and%20places/High%20Voltage.png" alt="High Voltage" width="25"/> Before we begin...

> [!IMPORTANT]<br>
> Naturally, you will need a router running OpenWrt with the necessary utilities pre-installed. But since you’ve found your way here, I assume that requirement is already met.

- Go 1.22+
 
&nbsp;

### <img src="https://raw.githubusercontent.com/Tarikul-Islam-Anik/Animated-Fluent-Emojis/master/Emojis/Objects/Hammer%20and%20Wrench.png" alt="Hammer and Wrench" width="25"/> What’s inside?

> [!WARNING]<br>
> Packages are tested on OpenWrt 23.05. If you used it with earlier or older releases, please let me know!

Package [`go-passwall`](https://pkg.go.dev/github.com/nomssc/go-passwall) provides a Go client for Passwall2, the proxy service for OpenWrt. A `Passwall` talks to a router remotely or runs commands locally, and exposes nodes, subscriptions, reachability measurements, and service lifecycle control.

```sh
go get github.com/nomssc/go-passwall
```

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/nomssc/go-passwall"
	"golang.org/x/crypto/ssh"
)

func main() {
	// Create a Passwall client using the default local connection! It's
	// very useful when your application is running on the box.
	p := gopasswall.New()
	defer p.Close()

	// Or use remote connection via SSH instead!
	// r, err := gopasswall.NewSSH(gopasswall.SSHConfig{...})
	// if err != nil {
	// 	log.Fatal(err)
	// }
	//
	// p := gopasswall.New(r)
	// defer pw.Close()
}
```

Let's look at other useful examples as well!

<details>
	<summary>Retrieving all Nodes</summary>

```go
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

nodes, err := p.AllNodesContext(ctx)
if err != nil {
	log.Fatal(err)
}

for _, node := range nodes.All() {
	fmt.Printf("%s (%s) group=%s\n", node.ID(), node.Name(), node.Group())
}
```
  
</details>

<details>
	<summary>Retrieving the Lead Node</summary>

```go
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

lead, err := p.LeadNodeContext(ctx)
if err != nil {
	log.Fatal(err)
}

if lead.ID() == "" {
	fmt.Println("Direct connection is active")
} else {
	fmt.Printf("Lead node: %s (%s)\n", lead.ID(), lead.Name())
}
```
  
</details>

<details>
	<summary>Changing the Lead Node</summary>

```go
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

// Pick a node by ID (e.g. from AllNodes) or use a preset.
err := p.ChangeLeadNodeContext(ctx, gopasswall.PresetNodeDirect)
if err != nil {
	log.Fatal(err)
}
```
  
</details>


<details>
	<summary>Testing Latency</summary>

```go
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

nodes, err := p.AllNodesContext(ctx)
if err != nil {
	log.Fatal(err)
}

results, err := p.PingContext(ctx, nodes.All()...)
if err != nil {
	log.Fatal(err)
}

for node := range results {
	if node.Error() != nil {
		fmt.Printf("%s: failed: %v\n", node.ID(), node.Error())
		continue
	}

	fmt.Printf("%s: HTTP %d in %v\n", node.ID(), node.Code(), node.Delay())
}
```
  
</details>

<details>
	<summary>Restarting the Service</summary>

```go
ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
defer cancel()

err := p.RestartContext(ctx)
if err != nil {
	log.Fatal(err)
}
```
  
</details>

Easy right? There's many more!

&nbsp;

### <img src="https://raw.githubusercontent.com/Tarikul-Islam-Anik/Animated-Fluent-Emojis/master/Emojis/Travel%20and%20places/Satellite.png" alt="Satellite" width="25"/> Also!

Tools created to make this project possible are made public. You can use these separately if you don't need the whole package. Let's dive deeper.

Package [`service`](https://pkg.go.dev/github.com/nomssc/go-passwall/tools/service) manages Passwall2 on an OpenWrt host. It reads and writes UCI configuration and controls the service through init.d.

```sh
go get github.com/nomssc/go-passwall/tools/service
```

Package [`subscription`](https://pkg.go.dev/github.com/nomssc/go-passwall/tools/subscription) refreshes Passwall2 subscriptions by running the `subscribe.lua` script on the target host.

```sh
go get github.com/nomssc/go-passwall/tools/subscription
```

Package [`test`](https://pkg.go.dev/github.com/nomssc/go-passwall/tools/test) measures node latency and reachability by running Passwall2's `url_test_node` strategy script on the target host.

```sh
go get github.com/nomssc/go-passwall/tools/test
```

&nbsp;

### <img src="https://raw.githubusercontent.com/Tarikul-Islam-Anik/Animated-Fluent-Emojis/master/Emojis/Hand%20gestures/Clapping%20Hands%20Light%20Skin%20Tone.png" alt="Clapping Hands Light Skin Tone" width="25"/> Have an idea?

Contributions are welcome, whether it's a bug report, an idea, a documentation fix, or a pull request.

- Found a bug? Open an issue describing what you expected and what happened. If it involves a specific OpenWrt version or UCI output, include it.
- Want to send code? For anything sizeable, please open an issue first so we can agree on the approach.

&nbsp;

### <img src="https://raw.githubusercontent.com/Tarikul-Islam-Anik/Animated-Fluent-Emojis/master/Emojis/People/Man%20Zombie.png" alt="Man Zombie" width="25"/> Thanks to...

- [@nomssc](https://github.com/nomssc)

&nbsp;

<p align="center">
	Copyright &copy; 2026
</p>

&nbsp;
