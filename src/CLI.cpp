#include "cli/CLI.hpp"
#include "core/Interface.hpp"
#include <iostream>
#include <sstream>
#include <vector>
#include <iomanip>
#include <sstream>
#include <random>
#include <fstream>
#include <nlohmann/json.hpp>
#include "core/Interface.hpp"
#include "core/Link.hpp"

using json = nlohmann::json;

std::string generateRandomMAC() {
    static std::random_device rd;
    static std::mt19937 gen(rd());
    static std::uniform_int_distribution<> dis(0, 255);

    std::stringstream ss;
    ss << "02"; // Bit lokal administratif
    for(int i=0; i<5; ++i) {
        ss << ":" << std::hex << std::setw(2) << std::setfill('0') << dis(gen);
    }
    return ss.str();
}

void CLI::executeCommand(const std::string& line) {
    std::stringstream ss(line);
    std::string cmd;
    ss >> cmd;

    std::vector<std::string> args;
    std::string arg;
    while (ss >> arg) args.push_back(arg);

    if (cmd == "create") handleCreate(args);
    else if (cmd == "link") handleLink(args);
    else if (cmd == "unlink") handleUnlink(args);
    else if (cmd == "topology") handleTopology();
    else if (cmd == "save") {
        if (!args.empty()) handleSave(args[0]);
    }
    else if (cmd == "load") {
        if (!args.empty()) loadTopology(args[0]);
    } else {
        std::cout << "Unknown command: " << cmd << std::endl;
    }
}

void CLI::handleCreate(const std::vector<std::string>& args) {
    // Validasi jumlah argumen: create <type> <name>
    if (args.size() < 2) {
        std::cout << "[Error] Penggunaan: create <host|router|switch> <name>" << std::endl;
        return;
    }

    std::string type = args[0];
    std::string name = args[1];

    // Cek duplikasi
    if (nodes.count(name)) {
        std::cout << "[Error] Node dengan nama '" << name << "' sudah ada!" << std::endl;
        return;
    }

    Node* newNode = nullptr;

    // Inisialisasi berdasarkan tipe. 
    // TODO: Milestone 1 &  menggunakan: newNode = new Host(name)
    newNode = new Node(name); 

    if (newNode) {
        // Simpan ke dalam map nodes
        nodes[name] = newNode;

        // Kasih interface
        if (type == "host") {
            Interface* iface = new Interface(newNode, 1, generateRandomMAC());
            newNode->addInterface(1, iface);
        } 
        else if (type == "router") {
            // Harusnya butuh inisialisasi manual port, tapi beri port 1 & 2 dari awal
            newNode->addInterface(1, new Interface(newNode, 1, generateRandomMAC()));
            newNode->addInterface(2, new Interface(newNode, 2, generateRandomMAC()));
        }
        else if (type == "switch") {
            // Untuk switch buat 4 port dulu
            for (int i = 1; i <= 4; ++i) {
                newNode->addInterface(i, new Interface(newNode, i, generateRandomMAC()));
            }
        }

        std::cout << "[System] Berhasil membuat " << type << " bernama " << name << "." << std::endl;
    }
}

void CLI::handleLink(const std::vector<std::string>& args) {
    if (args.size() < 2) {
        std::cout << "[Error] Penggunaan: link <node1:port> <node2:port> [delay]" << std::endl;
        return;
    }

    // Fungsi Helper String untu
    auto parseEndpoint = [&](std::string ep) -> Interface* {
        size_t pos = ep.find(':');
        std::string nodeName = (pos == std::string::npos) ? ep : ep.substr(0, pos);
        int port = (pos == std::string::npos) ? 1 : std::stoi(ep.substr(pos + 1));
        
        if (nodes.count(nodeName)) {
            return nodes[nodeName]->getInterface(port);
        }
        return nullptr;
    };

    Interface* ifA = parseEndpoint(args[0]);
    Interface* ifB = parseEndpoint(args[1]);
    int delay = (args.size() >= 3) ? std::stoi(args[2]) : 0; // Default delay 0ms jika tidak diisi

    if (ifA && ifB) {
        // Cek apakah interface sudah terpakai link lain
        if (ifA->getLink() || ifB->getLink()) {
            std::cout << "[Error] Salah satu port sudah terhubung dengan kabel lain!" << std::endl;
            return;
        }

        // Buat objek Link baru untuk menyambungkan keduanya
        Link* newLink = new Link(ifA, ifB, delay);
        links.push_back(newLink);

        std::cout << "[System] Berhasil menyambungkan " << args[0] << " ke " << args[1] << " (Delay: " << delay << "ms)" << std::endl;
    } else {
        std::cout << "[Error] Node atau Port tidak ditemukan!" << std::endl;
    }
}

void CLI::handleTopology() {
    std::cout << "\n================================================================================" << std::endl;
    std::cout << "                     MAGI SYSTEM - GE0FRONT NETWORK TOPOLOGY                    " << std::endl;
    std::cout << "================================================================================" << std::endl;

    if (nodes.empty()) {
        std::cout << "[STATUS: EMPTY] Tidak ada entitas yang terdeteksi di arena simulasi." << std::endl;
    } else {
        for (auto const& [name, node] : nodes) {
            std::cout << "\n[NODE: " << name << "]" << std::endl;
            
            auto const& nodeInterfaces = node->getAllInterfaces();
            
            if (nodeInterfaces.empty()) {
                std::cout << "  (Tidak ada interface aktif)" << std::endl;
            } else {
                for (auto const& [port, iface] : nodeInterfaces) {
                    std::cout << "  + Port " << std::setw(2) << port << " | MAC: " << iface->getMac();
                    
                    // Cek apakah ada Link yang terhubung
                    if (iface->getLink()) {
                        Interface* peer = iface->getLink()->getPeer(iface);
                        std::cout << " <---> CONNECTED [" << peer->getNode()->getName() << ":" << peer->getPortNumber() << "]";
                        std::cout << " | Delay: " << iface->getLink()->getDelay() << "ms";
                    } else {
                        std::cout << " | DISCONNECTED";
                    }
                    std::cout << std::endl;
                }
            }
        }
    }
    std::cout << "\n================================================================================" << std::endl;
    std::cout << "God's in his heaven, all's right with the world.                               " << std::endl;
    std::cout << "================================================================================\n" << std::endl;
}

void CLI::loadTopology(const std::string& filename) {
    std::ifstream file(filename);
    if (!file.is_open()) {
        std::cout << "[Error] File " << filename << " tidak ditemukan!" << std::endl;
        return;
    }

    json data;
    file >> data;

    // Load Hosts
    for (auto& h : data["hosts"]) {
        std::string name = h["name"];
        // TODO: Ganti pakai subclass host nantinya
        Node* node = new Node(name); 
        nodes[name] = node;
        Interface* iface = new Interface(node, 1, generateRandomMAC());
        node->addInterface(1, iface);
    }

    // Load Switches
    for (auto& s : data["switches"]) {
        std::string name = s["name"];
        Node* node = new Node(name); 
        nodes[name] = node;
        
        int num_ports = s["num_ports"];
        for (int i = 1; i <= num_ports; ++i) {
            Interface* iface = new Interface(node, i, generateRandomMAC());
            node->addInterface(i, iface);
        }
    }

    // Load Routers
    for (auto& r : data["routers"]) {
        std::string name = r["name"];
        Node* node = new Node(name); 
        nodes[name] = node;
        
        for (auto& inter : r["interfaces"]) {
            int port = inter["port"];
            Interface* iface = new Interface(node, port, generateRandomMAC());
            node->addInterface(port, iface);
        }
    }

    // Load Links
    for (auto& l : data["links"]) {
        std::vector<std::string> endpoints = l["endpoints"];
        int delay = l["delay"];

        // Helper function untuk parsing "NodeName:Port"
        auto parseEndpoint = [&](std::string ep) -> Interface* {
            size_t pos = ep.find(':');
            std::string nodeName = (pos == std::string::npos) ? ep : ep.substr(0, pos);
            int port = (pos == std::string::npos) ? 1 : std::stoi(ep.substr(pos + 1));
            
            if (nodes.count(nodeName)) {
                return nodes[nodeName]->getInterface(port); 
            }
            return nullptr;
        };

        Interface* ifA = parseEndpoint(endpoints[0]);
        Interface* ifB = parseEndpoint(endpoints[1]);

        if (ifA && ifB) {
            links.push_back(new Link(ifA, ifB, delay));
        }
    }
    std::cout << "[System] Topologi berhasil dimuat!" << std::endl;
}

void CLI::run() {
    std::string line;
    while (true) {
        std::cout << "Magi> ";
        if (!std::getline(std::cin, line) || line == "exit" || line == "quit") break;
        if (line.empty()) continue;
        executeCommand(line);
    }
}

void CLI::handleUnlink(const std::vector<std::string>& args) {
    if (args.size() < 2) {
        std::cout << "[Error] Penggunaan: unlink <node1:port> <node2:port>" << std::endl;
        return;
    }

    auto parseEndpoint = [&](std::string ep) -> Interface* {
        size_t pos = ep.find(':');
        std::string nodeName = (pos == std::string::npos) ? ep : ep.substr(0, pos);
        int port = (pos == std::string::npos) ? 1 : std::stoi(ep.substr(pos + 1));
        return (nodes.count(nodeName)) ? nodes[nodeName]->getInterface(port) : nullptr;
    };

    Interface* ifA = parseEndpoint(args[0]);
    Interface* ifB = parseEndpoint(args[1]);

    if (ifA && ifB && ifA->getLink() && ifA->getLink() == ifB->getLink()) {
        Link* linkToRemove = ifA->getLink();
        
        // Hapus referensi link pada kedua interface]
        ifA->setLink(nullptr);
        ifB->setLink(nullptr);

        // Hapus dari list links dan bebaskan memori
        for (auto it = links.begin(); it != links.end(); ++it) {
            if (*it == linkToRemove) {
                delete *it;
                links.erase(it);
                break;
            }
        }
        std::cout << "[System] Berhasil memutuskan kabel antara " << args[0] << " dan " << args[1] << "." << std::endl;
    } else {
        std::cout << "[Error] Tidak ada kabel yang menghubungkan kedua port tersebut!" << std::endl;
    }
}

void CLI::handleSave(const std::string& filename) {
    nlohmann::json out;
    out["hosts"] = nlohmann::json::array();
    out["switches"] = nlohmann::json::array();
    out["routers"] = nlohmann::json::array();
    out["links"] = nlohmann::json::array();

    // Untuk M0, kita masih nyimpen Node dasar. 
    for (auto const& [name, node] : nodes) {
        nlohmann::json nodeJson;
        nodeJson["name"] = name;
        out["hosts"].push_back(nodeJson);
    }

    for (Link* link : links) {
        nlohmann::json linkJson;
        
        Interface* ifA = link->getPeer(nullptr);
        Interface* ifB = link->getPeer(ifA);

        std::string epA = ifA->getNode()->getName() + ":" + std::to_string(ifA->getPortNumber());
        std::string epB = ifB->getNode()->getName() + ":" + std::to_string(ifB->getPortNumber());

        linkJson["endpoints"] = {epA, epB};
        linkJson["delay"] = link->getDelay();
        out["links"].push_back(linkJson);
    }

    std::ofstream file(filename);
    file << out.dump(4);
    std::cout << "[System] Topologi berhasil disimpan ke " << filename << std::endl;
}