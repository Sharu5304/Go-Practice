package main

import "fmt"

package main() {
    matrix := [3][3]int{
        {1, 0, 0},
        {0, 1, 0},
        {0, 0, 1},
    }

    identity := true

    for i := 0; i < 3; i++ {
        for j := 0; j < 3; j++ {

            if i == j && matrix[i][j] != 1 {
                identity = false
            }

            if i != j && matrix[i][j] != 0 {
                identity = false
            }
        }
    }

    if identity {
        fmt.Println("Identity Matrix")
    } else {
        fmt.Println("Not an Identity Matrix")
    }
}
}