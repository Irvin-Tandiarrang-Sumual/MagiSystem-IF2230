#include "core/Interface.hpp"
#include "core/Node.hpp"
#include "core/Link.hpp"

Interface::Interface(Node* node, int port, std::string mac) 
    : node(node), port_number(port), mac_address(mac), link(nullptr) {}

void Interface::send(const std::vector<uint8_t>& raw_bytes) {
    if (link) {
        link->transmit(this, raw_bytes);
    }
}

void Interface::receive(const std::vector<uint8_t>& raw_bytes) {
    node->handle_receive(this, raw_bytes);
}