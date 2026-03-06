-- Maze project-specific Neovim configuration

-- Set up which-key mappings for project commands
local ok, wk = pcall(require, "which-key")
if ok then
  wk.register({
    p = {
      name = "Project",
      r = { "<cmd>!make run<cr>", "Run game" },
      b = { "<cmd>!make build<cr>", "Build" },
      t = { "<cmd>!make test<cr>", "Run tests" },
      l = { "<cmd>!make lint<cr>", "Lint" },
      f = { "<cmd>!make fmt<cr>", "Format" },
      d = { "<cmd>!make docs<cr>", "Serve docs" },
      c = { "<cmd>!make clean<cr>", "Clean" },
      n = { "<cmd>!nix develop<cr>", "Nix develop shell" },
      N = { "<cmd>!nix run<cr>", "Nix run" },
    },
  }, { prefix = "<leader>" })
end

-- Go-specific settings
vim.opt_local.tabstop = 4
vim.opt_local.shiftwidth = 4
vim.opt_local.expandtab = false

-- Auto-format on save for Go files
vim.api.nvim_create_autocmd("BufWritePre", {
  pattern = "*.go",
  callback = function()
    vim.lsp.buf.format({ async = false })
  end,
})
