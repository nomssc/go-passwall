<h3 align="center">
  	<img src="assets/logo.webp" width="150"/><br/>
  	go-passwall
</h3>

<h6 align="center">
  	Multitool Go client for Passwall2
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

	// Or use a remote connection via SSH instead!
	// r, err := gopasswall.NewSSH(gopasswall.SSHConfig{...})
	// if err != nil {
	// 	log.Fatal(err)
	// }
	//
	// p := gopasswall.New(r)
	// defer p.Close()
}
```

Let's look at other useful examples as well!

<details>
	<summary>Retrieving all nodes</summary>

```go
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

nodes, err := p.UCI().NodeList().AllContext(ctx)
if err != nil {
	log.Fatal(err)
}

for _, node := range nodes {
	name, err := node.Name().GetContext(ctx)
	if err != nil {
		log.Fatal(err)
	}

	group, err := node.Group().GetContext(ctx)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%s (%s) group=%s\n", node.ID(), name, group)
}
```
  
</details>

<details>
	<summary>Retrieving the lead node</summary>

```go
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

id, err := p.UCI().Global().Node().GetContext(ctx)
if err != nil {
	log.Fatal(err)
}

switch id {
case "_direct":
	fmt.Println("Direct connection is active")
case "_close", "":
	fmt.Println("No active node")
default:
	node, err := p.UCI().NodeList().SingleContext(ctx, id)
	if err != nil {
		log.Fatal(err)
	}

	name, err := node.Name().GetContext(ctx)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Lead node: %s (%s)\n", node.ID(), name)
}
```
  
</details>

<details>
	<summary>Changing the lead node</summary>

```go
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

// Set the lead node to a node ID or a preset such as "_direct" or "_close".
err := p.UCI().Global().Node().SetContext(ctx, "_direct")
if err != nil {
	log.Fatal(err)
}

err = p.UCI().CommitContext(ctx, "@global[0]", "node")
if err != nil {
	log.Fatal(err)
}

err = p.InitD().RestartContext(ctx)
if err != nil {
	log.Fatal(err)
}
```
  
</details>


<details>
	<summary>Testing delay</summary>

```go
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

nodes, err := p.UCI().NodeList().AllContext(ctx)
if err != nil {
	log.Fatal(err)
}

for _, node := range nodes {
	delay, err := node.PingContext(ctx)
	if err != nil {
		fmt.Printf("%s: failed: %v\n", node.ID(), err)
		continue
	}

	fmt.Printf("%s: %v\n", node.ID(), delay)
}
```
  
</details>

<details>
	<summary>Updating subscriptions</summary>

```go
ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
defer cancel()

subscriptions, err := p.UCI().SubscriptionList().AllContext(ctx)
if err != nil {
	log.Fatal(err)
}

for _, subscription := range subscriptions {
	err := subscription.UpdateContext(ctx)
	if err != nil {
		fmt.Printf("%s: failed: %v\n", subscription.ID(), err)
		continue
	}

	fmt.Printf("%s: updated\n", subscription.ID())
}
```
  
</details>

<details>
	<summary>Restarting the service</summary>

```go
ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
defer cancel()

err := p.InitD().RestartContext(ctx)
if err != nil {
	log.Fatal(err)
}
```
  
</details>

Easy right? There's many more!

&nbsp;

### <img src="https://raw.githubusercontent.com/Tarikul-Islam-Anik/Animated-Fluent-Emojis/master/Emojis/Travel%20and%20places/Satellite.png" alt="Satellite" width="25"/> Also!

Tools created to make this project possible are made public. You can use these separately if you don't need the whole package. Let's dive deeper.

Package [`app`](https://pkg.go.dev/github.com/nomssc/go-passwall/tools/app) manages Passwall2 on an OpenWrt host. It reads and writes UCI configuration and controls the service through init.d.

```sh
go get github.com/nomssc/go-passwall/tools/app
```

Package [`ping`](https://pkg.go.dev/github.com/nomssc/go-passwall/tools/ping) measures node latency and reachability by running Passwall2's `url_test_node` strategy script on the target host.

```sh
go get github.com/nomssc/go-passwall/tools/ping
```

Package [`update`](https://pkg.go.dev/github.com/nomssc/go-passwall/tools/update) refreshes Passwall2 subscriptions by running the `subscribe.lua` script on the target host.

```sh
go get github.com/nomssc/go-passwall/tools/update
```

&nbsp;

<p align="center">
	Copyright &copy; 2026
</p>

&nbsp;
