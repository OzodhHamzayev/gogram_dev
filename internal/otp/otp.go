package otp

// login with one time password
// enter the email
// check the email is correct or not
// create 6 digit code
// code -> 5 attempts
// code -> cooldown -> after creating code the use have to wait to created 6 digit (60 sec)
// 


// user email ni  kiritadi
// bu email yoki yoq tekshiriladi
// 1 daqiqada 1 ta code yuborish mumkin bitta emailga 1 soatda 5 tadan kop yuborib bolmaydi


// code yaratilinadi. crypto.randomInt(0, 1_000_000) bilan
// code ning ozi emas uning hashi saqlanadi
// u bilan birga ttl xam beriladi odat 3 minut
// var urinishda attempts oshib boradi  5 taga yetganda qayta code kirita olmaydi
// va bu otp ni redis bilan qilamiz
// code ni tekshirish
// code bormi muddati otmaganmi. tekshiriladi
// attempts >= 5 kod bloklanadi va yangisini sorash kerak boladi
//

