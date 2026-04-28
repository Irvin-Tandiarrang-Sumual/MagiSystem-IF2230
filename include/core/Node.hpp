#ifndef NODE_HPP
#define NODE_HPP

#include <string>
#include <map>
#include <vector>
#include <cstdint>

class Interface; // Forward declaration

class Node {
    protected:
        std::string name;
        std::map<int, Interface*> interfaces;

    public:
        Node(std::string name);
        virtual ~Node() = default;

        std::string getName() const { return name; }
        
        virtual void handle_receive(Interface* in_interface, const std::vector<uint8_t>& bytes) {}
        
        void addInterface(int port, Interface* interface);

        Interface* getInterface(int port) {
            if (interfaces.count(port)) return interfaces[port];
            return nullptr;
        }

        const std::map<int, Interface*>& getAllInterfaces() const {
            return interfaces;
        }
};

#endif