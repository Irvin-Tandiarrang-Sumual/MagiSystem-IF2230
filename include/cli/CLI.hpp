#pragma once
#include <string>
#include <vector>
#include <map>
#include "core/Node.hpp"
#include "core/Link.hpp"

class CLI {
    private:
        std::map<std::string, Node*> nodes;
        std::vector<Link*> links;

        void executeCommand(const std::string& line);
        void handleCreate(const std::vector<std::string>& args);
        void handleLink(const std::vector<std::string>& args);
        void handleTopology();
        void loadTopology(const std::string& filename);
        void handleUnlink(const std::vector<std::string>& args);
        void handleSave(const std::string& filename);
    
    public:
        void run();
};