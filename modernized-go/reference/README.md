# Comparison with the original COBOL

    cd modernized-go
    go run ./reference

The command runs seven programs (CBTRN02C, CBACT04C, CBTRN03C, CBEXPORT, CBIMPORT, PAUDBLOD, PAUDBUNL) and compares the
files they write, record by record, with the files the original COBOL writes for the same input. It prints the
first difference of each file. The exit code is 1 if any file differs, so it can run on every commit.

- `cobol/`: files written by the CardDemo COBOL programs, compiled with GnuCOBOL 3.2 (`-std=ibm -fsign=EBCDIC`).
  Indexed files are dumped in key order.
- `in/`: inputs that are not in `app/data/ASCII`: the posted transactions sorted by card, the report dates
  (2000-01-01 to 2099-12-31), and the load files of the IMS database (21 root segments, 202 child segments).

Not compared: run time stamps, FILLER at the end of a record, and the order of records in indexed files. The files of
PAUDBUNL are compared byte by byte.

CBIMPORT is compared with the input of CBEXPORT: what was exported must come back.
