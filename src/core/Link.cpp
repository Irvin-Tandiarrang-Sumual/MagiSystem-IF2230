#include "core/Link.hpp"
#include "core/Interface.hpp"
#include <thread>
#include <chrono>

Link::Link(Interface* a, Interface* b, int delay) 
    : interface_a(a), interface_b(b), delay_ms(delay) {
    interface_a->setLink(this);
    interface_b->setLink(this);
}

void Link::transmit(Interface* sender, const std::vector<uint8_t>& raw_bytes) {
    Interface* receiver = (sender == interface_a) ? interface_b : interface_a;

    if (delay_ms > 0) {
        std::this_thread::sleep_for(std::chrono::milliseconds(delay_ms));
    }

    if (receiver) {
        receiver->receive(raw_bytes);
    }
}