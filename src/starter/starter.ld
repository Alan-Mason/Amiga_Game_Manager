/* everything in one block, with the start code first: the program is position independent */
SECTIONS {
  . = 0;
  .text : { *(.text.first) *(.text .text.*) *(.rodata .rodata.*) *(.data .data.*) *(.bss .bss.* COMMON) }
  /DISCARD/ : { *(.note*) *(.comment*) *(.eh_frame*) }
}
