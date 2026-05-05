#ifndef PACKET_HPP
#define PACKET_HPP

#include <vector>
#include <cstdint>

class Packet {
    public:
        virtual ~Packet() = default;

        virtual std::vector<uint8_t> to_bytes() const = 0;
};

#endif