-- Plugins
merodi.enable.GFM()            
merodi.enable.AutoHeadingID()  
merodi.enable.HTMLAttr()       

-- Build
if merodi.action() == "build" then
	merodi.log.info("Start Building")
	merodi.log.info("mode: " .. merodi.build_mode())

	merodi.hook("before_read", function(page)
		merodi.log.info("Building: " .. page.mdpath)
	end)

end


-- Watch
merodi.watch.add("src/md")
merodi.watch.add("src/templates")
merodi.watch.add("src/plugins")

merodi.hook("on_start_watching", function()
	merodi.log.info("Start watching")
end)

merodi.hook("on_file_changed", function(mode, filepath)
	if mode == "WRITE" then
		merodi.log.info("file_changed: " .. filepath)
	end
end)
