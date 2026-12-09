# Networking & Discovery

SIEMSeasy is modelled after distributed systems and requires someway to communicate
data without errors occurring. This document will discuss how SIEMSeasy implements
networking and the various techniques and implementations surrounding it.

## SIEMSeasy Log Transport Protocol - SLTP (Rev. 1)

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

## SIEMSeasy Log Transport Protocol - SLTP (Rev. 2)

I fixed a fatal flaw of SLTP that was present in the original revision. The delimiter
based approach as discussed earlier could potentially break the stream parser if a 
sequence of bytes matched the magic bytes, potentially leading to corrupted data and
errors in the protobuf parser since incomplete payloads are passed through.

The flags in the first revision also holds up 2 bytes for flags when more than half of
them are completely empty. Revision 2 shrinks the flags to just a single byte and still
has enough empty bits for any future needs. This can be changed if needed. Continuing
with changes in the header, with the removal of the delimiter, the total header size
has shrunk down to half the size at just 5 bytes. The length now represents the entire 
frame length rather than just that of the payload.

The maximum size still remains the same at 2<sup>32</sup>-1. I have ran some basic tests
for now just to test if the logs are transferred intact from the worker to the manager
without errors and they seem to work. Further tests need to be run though but that's for
later.

### Addendum I (09/12/26)

I have added `bufio.Writer` on the worker's side. This alone sped up the whole process
by about 533%. The problem with the original implementation was that it would call 
`net.Conn.Write()` repeatedly and each one of them made a syscall. With this change,
it should create a buffer and flush results only after the buffer is full AND once
after the main loop to flush remaining data.

I created a small synthetic benchmark to test the new improvements. It would send 1
million log events between the manager and worker on loopback. This test isn't 
reflective of real world performance, but it's good to visualise where the bottlenecks 
lie in principle. Both of these benchmarks were made on top of mTLS.

The original implementation managed to transmit 1 million messages down in about 7.4s
± 0.2s. To put that into a more measurable metric, That is about 135,000 logs/s. It was
quite impressive for a naive implementation. After the new addition, the time dropped
all the way down to just 1.35s on average with the same amount of variance. Again, that
would be about 740,000 logs/s all on a single TCP connection which is impressive.

There are still quite a bit more improvements that could be made such as reusing backing
arrays with `sync.Pool` and more and using the improved `vtprotobuf` by Vitess over the 
bog-standard protobuf library made by Google. I'm still quite satisfied by the current
implementation and I don't think it will be a bottleneck for the time being. I'm going
to work on implementing the other aspects of SIEMSeasy before even thinking of 
optimising SLTP again.

## mTLS and Certificate Management

Implemented mTLS recently. It was a pretty small addition and much easier than I thought
it would. the TLS library wraps around net.Conn interface so the functions that I had
already written were pretty much set and work just fine.

Instead of repurposing the old TCP code, I decided to just write new functions that
loaded the certs and created new listeners and dialers and kept the same control flow
and everything. It was honestly quite satisfying and minimised the amount of code
refactoring that needed to be done for me.

Wrapping my head around certificate generation is another beast. I thought of working 
on it but I decided against building it right now. I tried to wrap my head around 
understanding how X.509 works and stuff but it's just something beyond me right now.

It is also more of a quality of life feature than something essential. I decided to 
just stick with more important business logic and build out the backbone before 
getting too deep into making the app easier to use. Maybe sometime in the future
once the rule engine and networking part has been fully sorted out, I can handle this
stuff then.

## UDP Network Discovery






