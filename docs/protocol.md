# SMM Protocol specification

---

This application develops SMM (Simple Monitoring Messages), a very simple Publisher Subscriber protocol to deliver the system's metrics in a readable way.

### Main characterístics

- **Format:** NDJSON, with minimal header.
- **Transport:** TCP, aiming connection relaiability in faulty networks.
- **Delivery semnatics:** At-Most-Once.
- **Drop policy:** Drop oldest at data messages, not to the connection control ones.
- **Conenction limits:** Servers use a queue with limitated message capacity.
- **Connection management:** Ther's no central broker, and all the topics of a same publisher must be sent in only one connection with a same client.


### Message format

Every message follow this envelope:

```json
{
  type: String
  topic: String | null
  payload: Any | null
}
```

Some kinds of message may have different payloads, each one being handled by the application. The following table shows every SMM message type and it's intended use:

| Type | Direction        | Has topic | has payload | Intended use |
| ---- | ---------------- | --------- | ----------- | ------------ |
| HEY  | Server to Client | NO | YES | Sends the publisher readable identifier and the disponible topics |
| SUB  | Client to Server | NO | YES | Client starts a subscription at a topic |
| SYS  | Server to Client | YES | YES | Server responds SUB, confirming a subscription, and passing system's topic metadata at payload  |
| SNP  | Server to Client | YES | YES | Server publishes collected metrics for that topic
| FIN  | Client to Server | YES | NO | Client terminates the subscription |
| ERR  | Server to Client | YES | YES |Sent in case of failure during subscription process |


### Communication flow

The following diagram shows a normal communication flow withing topic in it's entirety:

```mermaid
sequenceDiagram
    autonumber
    participant P as Publisher
    participant S as Subscriber

    S-->>P: TCP connection
    P-->>S: Hey
    S-->>P: SUB
    P-->>S: SYS

    loop periodical publication
        P-->>S: SNP
    end

    S-->>P: FIN

    note over S,P: TCP connection remains open until every topic is closed
```

Notice that the subscriber only informs it's disconection, expecting that the publisher will alwayes receive and close it at it's side without any aditional acknowledgment message. Therefore, after a `FIN` package is sent, the subscriber must close it's connection emmediately.

Besides, if anything goes wrong at the publisher or the `SUB`, `ACK`, `MSG` exchange, the publisher must responde with `ERR` and close it's side of the connection.


### Payloads obligations

- **HEY:** Must contain the publisher's inner identifier, version and a list with every topic name
- **SYS:** Must be the topic's application specific metadata
- **SUB:** Must be the topic's name
- **SNP:** Must have a counter of the collect, it's timestamp and application specific data at `data` field
- **ERR:** Must bring the error code.

Notice that only `HEY` and `SNP` have a internal structure for it's payload. Here it goes some exmples for them:

```json
{
  type: "HEY",
  payload: {
    version: 1,
    identifier: "A very nice publisher",
    topics: ["CPU1", "CPU2", "Memory", "Network"]
  }
}
```

```json
{
  type: "SNP",
  topic: "memory"
  payload: {
    count: 28,
    timestamp: "1898-03-19T18:00:00Z",
    data: {
      // Application specific information
    }
  }
}
```
