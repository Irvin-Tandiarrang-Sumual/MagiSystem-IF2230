#include <iostream>
#include "cli/CLI.hpp"

int main(int argc, char* argv[]) {
    std::cout << "========================================" << std::endl;
    std::cout << "    MAGI SYSTEM: OSI Layer Simulator    " << std::endl;
    std::cout << "         Status: EMERGENCY RED          " << std::endl;
    std::cout << "========================================" << std::endl;

    CLI cli;
    
    if (argc > 1) {
        // cli.loadTopology(argv[1]);
    }

    cli.run();

    return 0;
}