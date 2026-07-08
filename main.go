package main
import "fmt"



func fizzbuzz(n int){
	for i:=1; i<=n;i++{
		if i%3==0 && i%5==0{
			fmt.Println("FizzBuzz")
		} else if i%3==0{
			fmt.Println("Fizz")
		}else if i%5==0{
			fmt.Println("Buzz")
		}else{
			fmt.Println(i)
		}
	}
}

func selector(){
	roles := make(map[string]string)
	roles["Alice"]   = "Admin"
	roles["Bob"]     = "DevOps Engineer"
	roles["SecBot"]  = "Incident Responder"
    roles["Guest"]   = "ReadOnly"
    roles["Malory"]  = "Threat Hunter"
    roles["Sam"]     = "Compliance Auditor"
	var name string
	fmt.Println("Enter a name:")
	fmt.Scan(&name)
	_,ok := roles[name]
	if ok {
		fmt.Println(roles[name])
	}else{
		fmt.Println("This name doesn't exist")
	}

	



}





func main(){
	fmt.Println("Choose a number:")
	var n int
	fmt.Scanln(&n)
	fizzbuzz(n)
	selector()
	
	

}

