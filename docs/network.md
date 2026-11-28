# Networking & Discovery

SIEMSeasy is modelled after distributed systems and requires someway to communicate
data without errors occurring. This document will discuss how SIEMSeasy implements
networking and the various techniques and implementations surrounding it.

### SLTP (SIEMSeasy Log Transport Protocol)

SLTP is a brand new application-layer protocol that I've created just for SIEMSeasy. 
It's sole purpose is to transmit logs as efficiently as possible with minimal overhead. 
The current implementation is just a minimum viable product and has small flaws that
could make it production-ready. The content below is not final and is subject to
changes. The issues will be addressed in future updates to make SIEMSeasy enterprise
ready.

First and foremost, SLTP is a connection-oriented protocol. It encapsulates itself
within TCP and TLS allowing for reliable and confidential data transfer. Data is
represented in binary as opposed to human-readable plain text format like HTTP
allowing for higher data throughput and minimal time spend decoding the message.

Currently, SLTP adds a 10 byte header to each payload to form a complete message.
The header consists of 3 parts primarily. 4 bytes are assigned for delimiters. 
The next 2 bytes are used as flags for transmission. The last 4 bytes is used to 
denote the length of the payload. The last part of the message is the actual payload
which is variable in length. It is limited to 2<sup>32</sup> - 1 bytes as the length 
field is represented in code with an unsigned 32-bit integer.

Currently, the issue with SLTP is that it only uses delimiters to segregate messages.
This could potentially mean that if the same bytes as the delimiter appeared in the 
payload or other part of the header, it could lead to the parser breaking down. This
can be addressed with a full frame-length being checked. This will be something I will
implement down the line since I'm too lazy to fix it now.

### mTLS and Certificate Management

### UDP Network Discovery






