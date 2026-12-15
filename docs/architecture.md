# Gopulse architecture

The system aims to use pub/sub, allowing different clients to connect with different servers' resource topics.

### Communication

- **Model:** Pub/sub without a broker
- **Transport layer:** TCP with persistence
- **Protocol:** Minimal... Still to be defined
- **Frequency of collect:** Configurable
- **Node descovery:** MDNS / DNS-SD

## Server

### Internal monitor

Built on top of `gopsutils`, this module runs at the background independently of the existence of established connections, exposing a subset of each library metrics in internal resource modules.

```mermaid
flowchart TB
    subgraph collectors_layer [Collectors]
        direction LR
        cpu_collector[CPU collector] ~~~ mem_collector[Memory collector] ~~~ disk_collector[Disk collector]
    end

    gopsutils[(gopsutils)]

    monitor[Monitor]

    gopsutils --> collectors_layer
    collectors_layer --> monitor
```

- **Monitor:** calls it's collectors periodcally and concurrently, awaits it's responses and publishes a system snapshot
- **Collectors:** Addapt it `gopsutils` to a smaller subset, with a padronied interface and configuring the library calls for the application's needs

#### System monitor
