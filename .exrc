" Maze project-specific vim configuration
" All shortcuts under <leader>p

" Build and run
nnoremap <leader>pr :!make run<CR>
nnoremap <leader>pb :!make build<CR>

" Testing
nnoremap <leader>pt :!make test<CR>

" Linting and formatting
nnoremap <leader>pl :!make lint<CR>
nnoremap <leader>pf :!make fmt<CR>

" Documentation
nnoremap <leader>pd :!make docs<CR>

" Clean
nnoremap <leader>pc :!make clean<CR>

" Nix commands
nnoremap <leader>pn :!nix develop<CR>
nnoremap <leader>pN :!nix run<CR>
