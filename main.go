package main
import ("fmt"
"slices"
"encoding/json"
"os"
"math"
"time")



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
	role,ok := roles[name]
	if ok {
		fmt.Println(role)
	}else{
		fmt.Println("This name doesn't exist")}

}

func weather(temperature []float64){
	fmt.Printf("The minimum is: %v\n",slices.Min(temperature))
	fmt.Printf("The maximum is: %v\n",math.Round(slices.Max(temperature)))
	sum :=0.0
	for _,element := range temperature{
		sum += element
	}
	fmt.Printf("The average is: %v\n",sum/float64(len(temperature)))
}
type Logs struct{
		Timestamp string `json:"timestamp"`
		Event string `json:"event"`
		Severity string `json:"severity"`
		IP string `json:"ip"`

	}

func  log()error{
	data, err := os.ReadFile("./base_log.json")
	if err != nil{
		return err
	}
	var logs Logs
	err = json.Unmarshal(data, &logs)
	if err!=nil{
		return err
	}
	fmt.Printf("%+v",logs)
	return nil

}

func sleep(){
	defer fmt.Println("Cleaning done")
	for i:=5; i>=0;i--{
		fmt.Println(i)
		time.Sleep(1 * time.Second)
		

	}
	fmt.Println("BOOM!")
}



func main(){
	fmt.Println("Choose a number:")
	var n int
	fmt.Scanln(&n)
	fizzbuzz(n)
	selector()
	weather([]float64{21.5, 23.0, 19.8, 25.4, 22.1})
	err:= log()
	if err !=nil{
		fmt.Println("error")
	}
	sleep()

	
	
	

}

