# Dummy end rule added by fastmail-sieve CLI test
if header :is "X-Fastmail-Sieve-Dummy" "__fastmail_sieve_dummy_end_rule__" {
  stop;
}
