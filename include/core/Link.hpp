#ifndef LINK_HPP
#define LINK_HPP

#include <vector>
#include <cstdint>

class Interface;

class Link {
    private:
        Interface* interface_a;
        Interface* interface_b;
        int delay_ms;

    public:
        Link(Interface* a, Interface* b, int delay = 0);

        void transmit(Interface* sender, const std::vector<uint8_t>& raw_bytes);

        // Di Link.hpp
        Interface* getPeer(Interface* me) {
            return (me == interface_a) ? interface_b : interface_a;
        }

        int getDelay() const { return delay_ms; }
};

#endif