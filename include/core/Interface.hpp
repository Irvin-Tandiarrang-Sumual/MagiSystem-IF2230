#ifndef INTERFACE_HPP
#define INTERFACE_HPP

#include <string>
#include <vector>
#include <cstdint>

class Node;
class Link;

class Interface {
    private:
        Node* node;
        int port_number;
        std::string mac_address;
        Link* link;

    public:
        Interface(Node* node, int port, std::string mac);
        
        void setLink(Link* l) { link = l; }
        Node* getNode() const { return node; }
        std::string getMac() const { return mac_address; }
        Link* getLink() const { return link; } 
        int getPortNumber() const { return port_number; }

        void send(const std::vector<uint8_t>& raw_bytes);

        void receive(const std::vector<uint8_t>& raw_bytes);
};

#endif