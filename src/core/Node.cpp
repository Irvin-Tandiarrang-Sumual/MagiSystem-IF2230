#include "core/Node.hpp"
#include "core/Interface.hpp"

Node::Node(std::string name) : name(name) {}

void Node::addInterface(int port, Interface* interface) {
    interfaces[port] = interface;
}