Struct And Pointers

its like whole MVC Flow in Laravel but in 1 File. Understand this from another Go Project

so whats the difference with value and pointer receiver ?
A Value Receiver (func (p Product)) gives the method a temporary photocopy of your struct (so changes stay inside the method and disappear), whereas a 
Pointer Receiver (func (p *Product)) gives the method the actual memory address of your original struct (so changes update the real data permanently).

ok so the use of valuer Receiver is to copy data so that then can pass to program to run, but program can change any data if the method is inside value ?

 Value Receiver copies the struct and passes that copy into the method, so the method CAN change fields inside its own temporary copy, but the original struct outside the method stays completely unchanged.


When Real Go Developers Use Value Receivers

• Small, immutable data models that never change after creation—like time.Time, a Coordinate{Lat, Lng} GPS point, or a Money{Amount, Currency} struct where methods return a new value (func (m Money) Add(other Money) Money) instead of modifying the old one.
• For everything else (services, database stores, or structs with Update/Sell/Deposit methods), use a Pointer Receiver (*).