# gopulse 

A local hardware resource's monitor for distributed computers at a LAN (or a homelab, if you prefer), aiming to facilitate the inspection of each system's resource comsuption.

### functional requirements

#### For the tranmission server

- connection-independent, Background execution (as a daemon);
- Must collect raw data of CPU, memory, disk and network consumptions periodically;
- Muas have configurable collect frequencies
- Allow multiple clinets connected to it;
- Must send metrics for all its connected clients;
- Must serve an identity for it's published system;
- Must expose it's avaliability for connection at the network.


#### for the collector client

- Must find exposed servers to connect with;
- Allow selection and connection establishment with many servers simultaneously;
- Must receive data correctly;
- Must offer an general vision of the connected machines' received metrics in a terminal interface.


### Non-functional requirements

- Connections must be persistent;
- Indepentend collects: Slow or undisponible servers must not block the entire communication;
- Safety: No memory or session leaks;

### Communication

- **Model:** Pub/sub without a broker
- **Transport layer:** TCP with persistence
- **Protocol:** Minimal... Still to be defined
- **Frequency of collect:** Configurable
- **Node descovery:** MDNS / DNS-SD

---

### Implementation process

1. **Monitoring:** Implementation the periodical collect in modules and execution of individual tests.
2. **Daemon TCP:** Definition of topics, implementation of a persistent TCP server and tests of it's connections, message receives and concourrency.
3. **Client:** Implementation of the client logical behabior, making it able to connect with many servers, receive and present the data.
4. **IP descovery:** Implementation of the descovery mechanism, facilitation connections without fix ip dependencies.
5. **Interface:** Definition and implementation of the `TUI`, also chosing the usage of star-time parameters and internal key interactions.
