package main

import (
	"fmt"
	"os"
)

func getLinesChannel(f io.ReadCloser) <- chan string {
	out :=make(chan string ,1)
	go func(){
		defer f.close()
		defer close(out)
	}

		str:=""
	for{
		data:=make ([]byte ,100)
		n , err := f.Read(data)

		if err!=nil{
			break;
		}

		if i:= bytes.IndexByte(data ,'\n');i !=-1 {
			str +=string(data[:i])
			data= data[i+1:]
				out<-str
				str=""

		}
		str+=string(data)
	}
		if len(str)!=0{
			out<-str
		}
}

func main() {
	listener , err := net.listen("tcp" ,"8080")
	if err!=nil
   {
		fmt.Println("Error starting server:", err)
      }	



	  for{
		conn , err := listener.Accept()
		if err!=nil {
			fmt.Println("Error accepting connection:", err)
			continue
		}
	for line:= range getLinesChannel(conn){
		fmt.Println("Received line:", line)
	}
	  
	}

}